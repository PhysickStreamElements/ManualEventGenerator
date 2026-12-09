package rmq

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/rabbitmq/rabbitmq-amqp-go-client/pkg/rabbitmqamqp"
)

type ConnectionState uint8

const (
	DISCONNECTED ConnectionState = iota
	CONNECTING
	CONNECTED
)

type RMQ_Connection struct {
	cancelFunc context.CancelFunc
	// The function that will be executed if the connection to the rmq was aborted
	AbortFunc func(error)

	// The channel the messages will be sent into
	inpChan chan string

	State ConnectionState
	// The mutex that is used in the connection/disconnection process
	statusMutex sync.Mutex
}

// Initializes the connection
func NewRMQConnection() *RMQ_Connection {
	return &RMQ_Connection {
		cancelFunc: nil,
		State: DISCONNECTED,
		inpChan: nil,
		statusMutex: sync.Mutex{},
	}
}

func (self *RMQ_Connection) Connect(params *RMQ_ConnectionParams) error {
	var connection_string = params.get_conn_string()
	if len(connection_string) == 0 {
		return fmt.Errorf("Failed to form a connection string")
	}

	self.statusMutex.Lock()
	defer self.statusMutex.Unlock()

	var ctx, cancel = context.WithCancel(context.Background())
	var inp_chan = make(chan string, 1) // todo: move the buf size to the config

	self.cancelFunc = cancel
	self.inpChan = inp_chan

	go rmq_worker(ctx, connection_string, params.QueueName, inp_chan,
	func(state ConnectionState) {
		self.SetState(state)
	}, 

	func(err error) {
		slog.Error("The connection to the RMQ failed", slog.String("error", err.Error()))
		if (self.AbortFunc != nil) { self.AbortFunc(err) }
		self.Disconnect()
	})
	return nil
}

func (self *RMQ_Connection) SetState(newState ConnectionState) {
	self.statusMutex.Lock()
	defer self.statusMutex.Unlock()

	self.State = newState
}

func (self *RMQ_Connection) Disconnect() {
	if self.State == DISCONNECTED {
		slog.Info("Tried to close a closed RMQ connection")
		return
	}

	self.statusMutex.Lock()
	defer self.statusMutex.Unlock()

	if self.cancelFunc != nil { self.cancelFunc() }
	self.State = DISCONNECTED
	close(self.inpChan)
}

func (self *RMQ_Connection) Send(msg string) error {
	if self.State != CONNECTED {
		return fmt.Errorf("The client is disconnected")
	}

	self.inpChan <- msg
	return nil
}

func rmq_worker(
	ctx context.Context,
	url string,
	queue string,
	inp_chan chan string,
	setState func(ConnectionState),
	disconnectFn func(error),
) {
	setState(CONNECTING)

	var env = rabbitmqamqp.NewEnvironment(url, nil)
	var conn, err = env.NewConnection(ctx)
	if err != nil {
		disconnectFn(err)
		return
	}

	defer func(){
		if err := env.CloseConnections(context.Background()); err != nil {
			slog.Warn("Failed to dicsonnect the rmq worker", slog.String("err", err.Error()))
		}
	}()

	_, err = conn.Management().DeclareQueue(ctx, &rabbitmqamqp.QuorumQueueSpecification {
		Name: queue,
	})

	if err != nil {
		disconnectFn(err)
		return
	}

	var publisher, pubErr = conn.NewPublisher(ctx, &rabbitmqamqp.QueueAddress{Queue: queue}, nil)
	if pubErr != nil {
		disconnectFn(pubErr)
		return
	}

	defer func() {
		if err := publisher.Close(context.Background()); err != nil {
			slog.Warn("Failed to close the rmq publisher", slog.String("err", err.Error()))
		}
	}()

	setState(CONNECTED)

	// Reading messages until we encounter an error
	disconnectFn(handle_messages(ctx, inp_chan, publisher))
}

func handle_messages(ctx context.Context, ch chan string, pub *rabbitmqamqp.Publisher) error {
	for msg := range ch {
		var res, err = pub.Publish(ctx, rabbitmqamqp.NewMessage([]byte(msg)))
		if err != nil { return err }

		switch res.Outcome.(type) {
		case *rabbitmqamqp.StateAccepted: break
		default:
			slog.Error("Unexpected publish outcome")
		}
		slog.Info("Sent a message", slog.String("msg", msg))
	}

	return fmt.Errorf("The input channel was closed")
}

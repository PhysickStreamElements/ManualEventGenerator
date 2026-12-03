package rmq

import (
	"fmt"
)

type RMQ_ConnectionParams struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	QueueName string `json:"queuename"`

	Address string `json:"address"`
	Port uint16    `json:"port"`
}

func (self *RMQ_ConnectionParams) get_conn_string() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/", 
		self.Username, self.Password, self.Address, self.Port)
}

func GetDefaultRMQParams() RMQ_ConnectionParams {
	return RMQ_ConnectionParams {
		Username: "dev",
		Password: "dev",
		QueueName: "events",

		Address: "localhost",
		Port: 5672,
	}
}

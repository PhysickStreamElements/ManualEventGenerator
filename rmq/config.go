package rmq

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
)

const CONFIG_FILE_LOCATION string = "config/rmq_settings.json"

type RMQ_ConnectionParams struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	QueueName string `json:"queuename"`

	Address string `json:"address"`
	Port uint16    `json:"port"`
}

func (self *RMQ_ConnectionParams) String() string {
	var parsed, err = json.MarshalIndent(self, "", "	")
	if err != nil { 
		slog.Error("Failed to serialize the rmq settings",
			slog.String("error", err.Error()))
		return ""
	}
	return string(parsed)
}

// Sets data from the serialized data from the json to the object
func (self *RMQ_ConnectionParams) Parse(serialized []byte) error {
	return json.Unmarshal(serialized, self)
}

func get_conf_from_config() (*RMQ_ConnectionParams, error) {
	var body, err = os.ReadFile(CONFIG_FILE_LOCATION)
	if err != nil { return nil, err }
	var outp = &RMQ_ConnectionParams{}
	if err := json.Unmarshal(body, outp); err != nil {
		return nil, err
	}
	return outp, nil
}

func (self *RMQ_ConnectionParams) get_conn_string() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/", 
		self.Username, self.Password, self.Address, self.Port)
}

func GetRMQParams() *RMQ_ConnectionParams {
	var read, err = get_conf_from_config()
	if err == nil {
		slog.Info("Read config from a saved file")
		return read
	}
	slog.Warn("Failed to read config from a saved file",
		slog.String("error", err.Error()))
	return &RMQ_ConnectionParams {
		Username: "dev",
		Password: "dev",
		QueueName: "events",

		Address: "localhost",
		Port: 5672,
	}
}

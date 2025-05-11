package ioc

import (
	"context"

	"github.com/IBM/sarama"
	articleEvents "github.com/inannan423/leaforum/internal/events/article"
	feedEvents "github.com/inannan423/leaforum/internal/events/feed"
	"github.com/spf13/viper"
)

func InitKafka() sarama.Client {
	type Config struct {
		Addrs []string `yaml:"addrs"`
	}
	saramaCfg := sarama.NewConfig()
	saramaCfg.Producer.Return.Successes = true
	var cfg Config
	err := viper.UnmarshalKey("kafka", &cfg)
	if err != nil {
		panic(err)
	}
	client, err := sarama.NewClient(cfg.Addrs, saramaCfg)
	if err != nil {
		panic(err)
	}
	return client
}

func NewSyncProducer(client sarama.Client) sarama.SyncProducer {
	res, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		panic(err)
	}
	return res
}

// Consumer 接口定义
type Consumer interface {
	Start(ctx context.Context) error
}

// NewConsumers 返回所有的消费者列表
func NewConsumers(articleConsumer articleEvents.Consumer, feedConsumer feedEvents.Consumer) []Consumer {
	return []Consumer{
		articleConsumer,
		feedConsumer,
	}
}

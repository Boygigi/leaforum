package elasticsearch

import (
	"crypto/tls"
	"net/http"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/inannan423/leaforum/config"
)

// NewClient 创建Elasticsearch客户端
func NewClient(cfg *config.ElasticSearchConfig) (*elasticsearch.Client, error) {
	esCfg := elasticsearch.Config{
		Addresses:     cfg.Addresses,
		Username:      cfg.Username,
		Password:      cfg.Password,
		RetryOnStatus: []int{502, 503, 504, 429},
		MaxRetries:    cfg.MaxRetries,
		// 设置超时时间和TLS配置
		Transport: &http.Transport{
			ResponseHeaderTimeout: time.Duration(cfg.RequestTimeout) * time.Second,
			TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
		},
	}

	client, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, err
	}

	return client, nil
}

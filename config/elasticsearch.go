package config

// ElasticSearchConfig ES configuration
type ElasticSearchConfig struct {
	// Addresses ES node addresses
	Addresses []string `json:"addresses"`
	// Username ES username
	Username string `json:"username"`
	// Password ES password
	Password string `json:"password"`
	// MaxRetries maximum number of retries
	MaxRetries int `json:"max_retries"`
	// RequestTimeout request timeout in seconds
	RequestTimeout int `json:"request_timeout"`
	// IndexPrefix index prefix, different environments can use different prefixes
	IndexPrefix string `json:"index_prefix"`
}

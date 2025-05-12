package config

// OSSConfig represents the Aliyun OSS configuration
type OSSConfig struct {
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	BucketName      string `yaml:"bucket_name"`
	BaseURL         string `yaml:"base_url"`
}

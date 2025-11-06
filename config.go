// config.go
package main



type Config struct {
	WebSocketServer struct {
		Host  string `yaml:"host"`
		Port  string `yaml:"port"`
		Token string `yaml:"token"`
	} `yaml:"websocket_server"`
	
	HTTPServer struct {
		Host  string `yaml:"host"`
		Port  string `yaml:"port"`
		Token string `yaml:"token"`
	} `yaml:"http_server"`
}

// 简单硬编码
func LoadConfig() *Config {
	config := &Config{}
	
	// 机器人框架的服务器地址
	config.WebSocketServer.Host = "127.0.0.1"
	config.WebSocketServer.Port = "3001"
	config.WebSocketServer.Token = "yU||m$2e[ou4%wOm"
	
	config.HTTPServer.Host = "127.0.0.1"
	config.HTTPServer.Port = "3000"
	config.HTTPServer.Token = "&,psaiIHeWz>SxQz"
	
	return config
}
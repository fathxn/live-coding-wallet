package model

type ServiceConfig struct {
	ServiceName    string `json:"service_name"`
	ServicePort    int    `json:"service_port"`
	ServiceTimeout int64  `json:"service_timeout"`
}

type DatabaseConfig struct {
	DatabaseHost     string `json:"database_host"`
	DatabasePort     string `json:"database_port"`
	DatabaseName     string `json:"database_name"`
	DatabaseUser     string `json:"database_user"`
	DatabasePassword string `json:"database_password"`
}

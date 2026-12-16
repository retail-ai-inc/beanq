package identity

import (
	"context"
	"time"
)

type Tenant struct {
	Id       string    `json:"id"`
	CreateAt time.Time `json:"createAt"`
	Code     string    `json:"code"`
	UpdateAt time.Time `json:"updateAt"`
	Mongo    Mongo     `json:"mongo"`
	Redis    Redis     `json:"redis"`
}

type Mongo struct {
	Host       string    `json:"host"`
	GCPHost    string    `json:"gcpHost"`
	Port       string    `json:"port"`
	DbName     string    `json:"dbName"`
	DbUsername string    `json:"dbUsername"`
	DbPassword string    `json:"dbPassword"`
	SSL        TenantSSL `json:"ssl"`
}

type Redis struct {
	Host     string    `json:"host"`
	GCPHost  string    `json:"gcpHost"`
	Port     string    `json:"port"`
	Password string    `json:"password"`
	SSL      TenantSSL `json:"ssl"`
}

type TenantSSL struct {
	On                bool   `json:"on"`
	VerifyCertificate bool   `json:"verifyCertificate"`
	HotReload         bool   `json:"hotReload"`
	CertFile          string `json:"certFile"`
}

type TenantGateway interface {
	List(context.Context, int64, int64) ([]Tenant, int64, error)
	Add(context.Context, Tenant) (string, error)
	Edit(context.Context, string, Tenant) error
	Delete(context.Context, string) error
	Get(context.Context, string) (*Tenant, error)
}

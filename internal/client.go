package internal

import (
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// NewClient crée le client S3 d'un endpoint.
func NewClient(ep Endpoint) (*minio.Client, error) {
	return minio.New(ep.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(ep.AccessKey, ep.SecretKey, ""),
		Secure: ep.SSL,
	})
}

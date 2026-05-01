package config

import "github.com/cloudinary/cloudinary-go/v2"

func NewCloudinary(cfg *Config) (*cloudinary.Cloudinary, error) {
	return cloudinary.NewFromParams(
		cfg.CloudinaryCloudName,
		cfg.CloudinaryAPIKey,
		cfg.CloudinaryAPISecret,
	)
}
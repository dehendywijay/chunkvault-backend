package dto

type CreateShareRequest struct {
    Permission   string  `json:"permission" validate:"required,oneof=read write"`
    Password     *string `json:"password"`
    ExpiresInSec *int    `json:"expires_in_seconds"`
    MaxDownloads *int    `json:"max_downloads"`
}
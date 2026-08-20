package oas

import "embed"

var (
	//go:embed api.yaml swagger/*
	EmbedSwagger embed.FS
)

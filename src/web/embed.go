package web

import "embed"

//go:embed admin/* templates/* locales/* assets/* shared/*
var FS embed.FS

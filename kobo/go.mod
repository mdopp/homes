module github.com/mdopp/homes/kobo

// 1.23 on purpose: the Kobo Touch runs Linux 2.6.35, Go 1.24 asks for 3.2
go 1.23.0

toolchain go1.23.12

require golang.org/x/image v0.25.0

require golang.org/x/text v0.23.0 // indirect

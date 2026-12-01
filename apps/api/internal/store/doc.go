// Package store implementa los repositorios del service sobre PostgreSQL, con las
// consultas generadas por sqlc en internal/repository. No tiene reglas de negocio: solo
// las guardas atómicas (WHERE estado = ..., FOR UPDATE) y la traducción de errores.
package store

// Package utils regroupe de petits helpers génériques, sans dépendance
// applicative. Ils peuvent être utilisés par n'importe quelle couche.
package utils

// EnvOr renvoie la valeur de la variable d'environnement, ou la valeur de repli
// lorsque la variable est vide ou absente.
func EnvOr(getenv func(string) string, key, fallback string) string {
	if value := getenv(key); value != "" {
		return value
	}
	return fallback
}

package main

import (
	"strconv"
	"strings"
)

// Premiere regle qui jsp si elle marche pour de vrai de vrai
func majuscule(mot string) string {
	if mot == "" {
		return mot
	}
	return strings.ToUpper(mot[:1]) + strings.ToLower(mot[1:])
}

// Deuxieme regle qui est vraiment pas ouf mais bon elle a l'air de marcher
func convert(mot string, base int) string {
	erreur := strconv.ParseInt(mot, base, 64)
	if erreur != nil {
		return "Erreur"
	}
	return strconv.FormatInt(erreur, 10)
}

package mixamen

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

var replacerTildes = strings.NewReplacer(
	"%", " porcentaje ",
	"n\u0303", "ñ",
	"\u0301", "",
	"\u0308", "",
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
)

type EntradaConcepto struct {
	Nombre  string
	Saberes []string
}

type entradaNormalizada struct {
	nombre  string
	tokens  []string
	saberes []string
}

type DiccionarioConceptos struct {
	entradas []entradaNormalizada
}

func NewDiccionarioConceptos(entradas []EntradaConcepto) (DiccionarioConceptos, error) {
	vistos := make(map[string]struct{}, len(entradas))
	norm := make([]entradaNormalizada, 0, len(entradas))

	for _, e := range entradas {
		nombre := strings.ToLower(strings.Join(strings.Fields(e.Nombre), " "))
		tokens := normalizarTokens(nombre)
		if len(tokens) == 0 {
			return DiccionarioConceptos{}, errors.New("el diccionario contiene un concepto vacío")
		}

		clave := strings.Join(tokens, " ")
		if _, dup := vistos[clave]; dup {
			return DiccionarioConceptos{}, fmt.Errorf("concepto duplicado en el diccionario: %q", nombre)
		}
		vistos[clave] = struct{}{}

		if len(e.Saberes) == 0 {
			return DiccionarioConceptos{}, fmt.Errorf("el concepto %q no está asociado a ningún saber", nombre)
		}

		saberes := make([]string, 0, len(e.Saberes))
		for _, cod := range e.Saberes {
			cod = strings.TrimSpace(cod)
			if cod == "" {
				return DiccionarioConceptos{}, fmt.Errorf("el concepto %q tiene un código de saber vacío", nombre)
			}
			saberes = append(saberes, cod)
		}

		norm = append(norm, entradaNormalizada{
			nombre:  nombre,
			tokens:  tokens,
			saberes: saberes,
		})
	}

	slices.SortStableFunc(norm, func(a, b entradaNormalizada) int {
		if res := cmp.Compare(len(b.tokens), len(a.tokens)); res != 0 {
			return res
		}
		return cmp.Compare(a.nombre, b.nombre)
	})

	return DiccionarioConceptos{entradas: norm}, nil
}

func (d DiccionarioConceptos) validarSaberes(saberes map[string]SaberBasico) error {
	for _, e := range d.entradas {
		for _, cod := range e.saberes {
			if _, ok := saberes[cod]; !ok {
				return fmt.Errorf("el concepto %q referencia el saber inexistente %q", e.nombre, cod)
			}
		}
	}
	return nil
}

func normalizarTokens(texto string) []string {
	limpio := replacerTildes.Replace(strings.ToLower(texto))
	return strings.FieldsFunc(limpio, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

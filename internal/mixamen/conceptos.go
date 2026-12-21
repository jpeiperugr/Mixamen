package mixamen

import (
	"slices"
	"strings"
	"unicode"
)

var replacerTildes = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
)

var palabrasVacias = map[string]struct{}{
	"ante": {}, "bajo": {}, "cada": {}, "como": {}, "cual": {}, "cuando": {},
	"desde": {}, "donde": {}, "entre": {}, "esta": {}, "este": {}, "estos": {},
	"forma": {}, "formas": {}, "hacer": {}, "hacia": {}, "hasta": {}, "mediante": {},
	"modo": {}, "modos": {}, "otros": {}, "otras": {}, "para": {}, "pero": {},
	"puede": {}, "pueden": {}, "sobre": {}, "tiene": {}, "tienen": {}, "todo": {},
	"todos": {}, "todas": {}, "usar": {}, "usando": {}, "uso": {}, "utilizar": {},
	"utilizando": {}, "vida": {}, "cotidiana": {}, "diferentes": {}, "diversas": {},
	"calcula": {}, "resuelve": {}, "determina": {}, "halla": {}, "indica": {},
}

func aislarConceptos(texto string) []string {
	limpio := replacerTildes.Replace(strings.ToLower(texto))
	palabras := strings.FieldsFunc(limpio, func(r rune) bool {
		return !unicode.IsLetter(r)
	})

	vistos := make(map[string]struct{}, len(palabras))
	var conceptos []string
	for _, p := range palabras {
		if len(p) < 4 {
			continue
		}
		if _, ignorar := palabrasVacias[p]; ignorar {
			continue
		}
		raiz := normalizarPlural(p)
		if _, ignorar := palabrasVacias[raiz]; ignorar {
			continue
		}
		if _, ya := vistos[raiz]; !ya {
			vistos[raiz] = struct{}{}
			conceptos = append(conceptos, raiz)
		}
	}
	slices.Sort(conceptos)
	return conceptos
}

func normalizarPlural(palabra string) string {
	if len(palabra) > 5 && strings.HasSuffix(palabra, "ces") {
		return palabra[:len(palabra)-3] + "z"
	}
	for _, sufijo := range []string{"les", "res", "des", "nes"} {
		if len(palabra) > 5 && strings.HasSuffix(palabra, sufijo) {
			return palabra[:len(palabra)-2]
		}
	}
	if len(palabra) > 4 && strings.HasSuffix(palabra, "s") {
		return palabra[:len(palabra)-1]
	}
	return palabra
}

func contarCoincidencias(base, consulta []string) int {
	total := 0
	for _, c := range consulta {
		if slices.Contains(base, c) {
			total++
		}
	}
	return total
}

package mixamen

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var replacerTildes = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
)

var palabrasVacias = map[string]struct{}{
	"ante": {}, "bajo": {}, "cada": {}, "calcula": {}, "calcular": {},
	"como": {}, "cotidiana": {}, "cotidiano": {}, "cual": {}, "cuando": {},
	"desde": {}, "determina": {}, "determinar": {}, "diferente": {},
	"diversa": {}, "diverso": {}, "donde": {}, "entonces": {}, "entre": {},
	"esas": {}, "esos": {}, "esta": {}, "estan": {}, "este": {}, "esto": {},
	"forma": {}, "hacer": {}, "hacia": {}, "halla": {}, "hallar": {},
	"hasta": {}, "indica": {}, "indicar": {}, "mediante": {}, "modo": {},
	"otra": {}, "otro": {}, "para": {}, "pero": {}, "puede": {}, "pueden": {},
	"resuelve": {}, "resolver": {}, "sentido": {}, "sobre": {}, "tiene": {},
	"tienen": {}, "toda": {}, "todo": {}, "unas": {}, "unos": {}, "usar": {},
	"usando": {}, "utilizar": {}, "utilizando": {}, "vida": {},
}

func aislarConceptos(texto string) []string {
	limpio := replacerTildes.Replace(strings.ToLower(texto))
	palabras := strings.FieldsFunc(limpio, func(r rune) bool {
		return !unicode.IsLetter(r)
	})

	vistos := make(map[string]struct{}, len(palabras))
	var conceptos []string
	for _, p := range palabras {
		if utf8.RuneCountInString(p) < 4 {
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

var palabrasInvariables = map[string]struct{}{
	"atlas": {}, "jueves": {}, "lunes": {}, "martes": {},
	"menos": {}, "miercoles": {}, "viernes": {}, "virus": {},
}

func normalizarPlural(palabra string) string {
	n := utf8.RuneCountInString(palabra)
	if n <= 4 || strings.HasSuffix(palabra, "sis") {
		return palabra
	}
	if _, ok := palabrasInvariables[palabra]; ok {
		return palabra
	}
	if strings.HasSuffix(palabra, "ces") &&
		!strings.HasSuffix(palabra, "tices") &&
		!strings.HasSuffix(palabra, "dices") {
		return palabra[:len(palabra)-3] + "z"
	}
	for _, sufijo := range []string{"ales", "eles", "iles", "oles", "ules", "ades", "udes", "ones", "enes", "anes", "unes"} {
		if n >= 6 && strings.HasSuffix(palabra, sufijo) {
			return palabra[:len(palabra)-2]
		}
	}
	for _, sufijo := range []string{"ares", "ores"} {
		if n >= 5 && strings.HasSuffix(palabra, sufijo) {
			return palabra[:len(palabra)-2]
		}
	}
	if strings.HasSuffix(palabra, "s") {
		return palabra[:len(palabra)-1]
	}
	return palabra
}

func contarCoincidencias(base, consulta []string) int {
	total := 0
	i, j := 0, 0
	for i < len(base) && j < len(consulta) {
		switch cmp.Compare(base[i], consulta[j]) {
		case -1:
			i++
		case 1:
			j++
		default:
			total++
			i++
			j++
		}
	}
	return total
}

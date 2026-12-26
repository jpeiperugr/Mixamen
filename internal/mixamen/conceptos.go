package mixamen

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var replacerTildes = strings.NewReplacer(
	"%", " porcentaje ",
	"n\u0303", "ñ",
	"\u0301", "",
	"\u0308", "",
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

func aislarTerminos(texto string) []string {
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
	"atlas": {}, "compas": {}, "interes": {}, "isosceles": {},
	"jueves": {}, "lunes": {}, "martes": {}, "menos": {},
	"miercoles": {}, "pitagoras": {}, "tales": {}, "thales": {},
	"viernes": {}, "virus": {},
}

var pluralesIrregulares = map[string]string{
	"afines":    "afin",
	"balances":  "balance",
	"compases":  "compas",
	"ejes":      "eje",
	"intereses": "interes",
	"leyes":     "ley",
	"redes":     "red",
}

func normalizarPlural(palabra string) string {
	if singular, ok := pluralesIrregulares[palabra]; ok {
		return singular
	}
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

type EntradaConcepto struct {
	Nombre    string
	Saberes   []string
	Contextos map[string][]string
}

type entradaNormalizada struct {
	nombre    string
	tokens    []string
	saberes   []string
	contextos map[string][]string
}

type DiccionarioConceptos struct {
	contextos map[string][][]string
	entradas  []entradaNormalizada
	ignorar   [][]string
}

func NewDiccionarioConceptos(ignorar []string, contextos map[string][]string, entradas []EntradaConcepto) (DiccionarioConceptos, error) {
	ignNorm := make([][]string, 0, len(ignorar))
	for _, frase := range ignorar {
		tokens := normalizarTokens(frase)
		if len(tokens) == 0 {
			return DiccionarioConceptos{}, errors.New("la lista ignorar contiene una expresión vacía")
		}
		ignNorm = append(ignNorm, tokens)
	}
	ctxNorm := make(map[string][][]string, len(contextos))
	for nombre, frases := range contextos {
		clave := strings.TrimSpace(nombre)
		if clave == "" {
			return DiccionarioConceptos{}, errors.New("el nombre del contexto no puede estar vacío")
		}
		for _, frase := range frases {
			tokens := normalizarTokens(frase)
			if len(tokens) == 0 {
				return DiccionarioConceptos{}, fmt.Errorf("el contexto %q contiene una expresión vacía", clave)
			}
			ctxNorm[clave] = append(ctxNorm[clave], tokens)
		}
	}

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

		saberesBase := make([]string, 0, len(e.Saberes))
		for _, cod := range e.Saberes {
			cod = strings.TrimSpace(cod)
			if cod == "" {
				return DiccionarioConceptos{}, fmt.Errorf("el concepto %q tiene un código de saber vacío", nombre)
			}
			saberesBase = append(saberesBase, cod)
		}

		saberesCtx := make(map[string][]string, len(e.Contextos))
		totalCtx := 0
		for ctx, codigos := range e.Contextos {
			if _, ok := ctxNorm[ctx]; !ok {
				return DiccionarioConceptos{}, fmt.Errorf("el concepto %q usa el contexto inexistente %q", nombre, ctx)
			}
			for _, cod := range codigos {
				cod = strings.TrimSpace(cod)
				if cod == "" {
					return DiccionarioConceptos{}, fmt.Errorf("el concepto %q tiene un código de saber vacío en contexto %q", nombre, ctx)
				}
				saberesCtx[ctx] = append(saberesCtx[ctx], cod)
				totalCtx++
			}
		}

		if len(saberesBase) == 0 && totalCtx == 0 {
			return DiccionarioConceptos{}, fmt.Errorf("el concepto %q no está asociado a ningún saber", nombre)
		}

		norm = append(norm, entradaNormalizada{
			nombre:    nombre,
			tokens:    tokens,
			saberes:   saberesBase,
			contextos: saberesCtx,
		})
	}

	slices.SortStableFunc(norm, func(a, b entradaNormalizada) int {
		if res := cmp.Compare(len(b.tokens), len(a.tokens)); res != 0 {
			return res
		}
		return cmp.Compare(a.nombre, b.nombre)
	})

	return DiccionarioConceptos{
		ignorar:   ignNorm,
		contextos: ctxNorm,
		entradas:  norm,
	}, nil
}

func (d DiccionarioConceptos) validarSaberes(saberes map[string]SaberBasico) error {
	for _, e := range d.entradas {
		for _, cod := range e.saberes {
			if _, ok := saberes[cod]; !ok {
				return fmt.Errorf("el concepto %q referencia el saber inexistente %q", e.nombre, cod)
			}
		}
		for _, codigos := range e.contextos {
			for _, cod := range codigos {
				if _, ok := saberes[cod]; !ok {
					return fmt.Errorf("el concepto %q referencia el saber inexistente %q", e.nombre, cod)
				}
			}
		}
	}
	return nil
}

func (d DiccionarioConceptos) contextosActivos(tokens []string, ocupado []bool) map[string]bool {
	activos := make(map[string]bool, len(d.contextos))
	for nombre, frases := range d.contextos {
		for _, frase := range frases {
			if contieneSecuencia(tokens, ocupado, frase) {
				activos[nombre] = true
				break
			}
		}
	}
	return activos
}

func normalizarTokens(texto string) []string {
	limpio := replacerTildes.Replace(strings.ToLower(texto))
	crudas := strings.FieldsFunc(limpio, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	tokens := make([]string, 0, len(crudas))
	for _, p := range crudas {
		tokens = append(tokens, normalizarPlural(p))
	}
	return tokens
}

func contieneSecuencia(tokens []string, ocupado []bool, patron []string) bool {
	n := len(patron)
	for i := 0; i <= len(tokens)-n; i++ {
		if n > 0 && !slices.Contains(ocupado[i:i+n], true) && slices.Equal(tokens[i:i+n], patron) {
			return true
		}
	}
	return false
}

func (d DiccionarioConceptos) marcarIgnorados(tokens []string, ocupado []bool) {
	for _, patron := range d.ignorar {
		n := len(patron)
		for i := 0; i <= len(tokens)-n; i++ {
			if n > 0 && slices.Equal(tokens[i:i+n], patron) {
				for j := i; j < i+n; j++ {
					ocupado[j] = true
				}
			}
		}
	}
}

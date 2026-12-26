package datos

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jpeiperugr/Mixamen/internal/mixamen"
)

//go:embed diccionario_conceptos.json
var diccionarioPorDefecto []byte

type diccionarioJSON struct {
	Ignorar   []string            `json:"ignorar,omitempty"`
	Contextos map[string][]string `json:"contextos"`
	Conceptos []conceptoJSON      `json:"conceptos"`
}

type conceptoJSON struct {
	Nombre    string              `json:"nombre"`
	Saberes   []string            `json:"saberes"`
	Contextos map[string][]string `json:"contextos,omitempty"`
}

func cargarDiccionarioDefecto() (mixamen.DiccionarioConceptos, error) {
	var raw diccionarioJSON
	dec := json.NewDecoder(bytes.NewReader(diccionarioPorDefecto))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return mixamen.DiccionarioConceptos{}, fmt.Errorf("diccionario de conceptos inválido: %w", err)
	}

	entradas := make([]mixamen.EntradaConcepto, 0, len(raw.Conceptos))
	for _, c := range raw.Conceptos {
		entradas = append(entradas, mixamen.EntradaConcepto{
			Nombre:    c.Nombre,
			Saberes:   c.Saberes,
			Contextos: c.Contextos,
		})
	}
	return mixamen.NewDiccionarioConceptos(raw.Ignorar, raw.Contextos, entradas)
}

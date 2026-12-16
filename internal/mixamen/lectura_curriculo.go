package mixamen

import (
	"fmt"
	"html"
	"os"
	"regexp"
	"strings"
)

var (
	reCriterio = regexp.MustCompile(`<li[^>]*>\s*(\d+\.\d+)\.\s*([^<]+)</li>`)
	reBloque   = regexp.MustCompile(`<strong>([A-F])\.\s*([^<]+)</strong>`)
	reApartado = regexp.MustCompile(`<li[^>]*>\s*(\d+)\.\s*([^<\n]+)`)
	reItem     = regexp.MustCompile(`<li[^>]*>([^<]+)</li>`)
)

func leerCurriculoHTML(rutaHTML string) ([]CriterioEvaluacion, []SaberBasico, error) {
	datos, err := os.ReadFile(rutaHTML)
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo leer el currículo %q: %w", rutaHTML, err)
	}

	partes := strings.SplitN(string(datos), "<strong>Saberes b&aacute;sicos</strong>", 2)
	if len(partes) != 2 {
		return nil, nil, fmt.Errorf("el HTML no contiene la sección de saberes básicos")
	}

	criterios, err := extraerCriterios(partes[0])
	if err != nil {
		return nil, nil, err
	}
	saberes, err := extraerSaberes(partes[1])
	if err != nil {
		return nil, nil, err
	}
	return criterios, saberes, nil
}

func extraerCriterios(seccionHTML string) ([]CriterioEvaluacion, error) {
	coincidencias := reCriterio.FindAllStringSubmatch(seccionHTML, -1)
	if len(coincidencias) == 0 {
		return nil, fmt.Errorf("no se encontraron criterios de evaluación en el HTML")
	}

	criterios := make([]CriterioEvaluacion, 0, len(coincidencias))
	for _, m := range coincidencias {
		desc := limpiarHTML(m[2])
		crit, err := nuevoCriterioEvaluacion(m[1], desc)
		if err != nil {
			return nil, err
		}
		criterios = append(criterios, crit)
	}
	return criterios, nil
}

func extraerSaberes(seccionHTML string) ([]SaberBasico, error) {
	var saberes []SaberBasico
	var letraBloque, nombreBloque, numApartado string
	contadorItem := 0

	for _, linea := range strings.Split(seccionHTML, "\n") {
		if m := reBloque.FindStringSubmatch(linea); m != nil {
			letraBloque = m[1]
			nombreBloque = limpiarHTML(m[2])
			numApartado = ""
			contadorItem = 0
			continue
		}
		if m := reApartado.FindStringSubmatch(linea); m != nil && !strings.Contains(linea, "</li>") {
			numApartado = m[1]
			contadorItem = 0
			continue
		}
		if m := reItem.FindStringSubmatch(linea); m != nil && letraBloque != "" && numApartado != "" {
			contadorItem++
			codigo := fmt.Sprintf("%s.%s.%d", letraBloque, numApartado, contadorItem)
			saber, err := nuevoSaberBasico(codigo, nombreBloque, limpiarHTML(m[1]))
			if err != nil {
				return nil, err
			}
			saberes = append(saberes, saber)
		}
	}

	if len(saberes) == 0 {
		return nil, fmt.Errorf("no se encontraron saberes básicos en el HTML")
	}
	return saberes, nil
}

func limpiarHTML(texto string) string {
	return strings.TrimSpace(html.UnescapeString(texto))
}

package datos

import (
	"errors"
	"fmt"
	"html"
	"os"
	"regexp"
	"strings"

	"github.com/jpeiperugr/Mixamen/internal/mixamen"
)

var (
	reSeccionSaberes = regexp.MustCompile(`(?i)<strong>\s*Saberes\s+b(?:&aacute;|á|&#225;)sicos\s*</strong>`)
	reFooter         = regexp.MustCompile(`(?i)<footer\b`)
	reCriterio       = regexp.MustCompile(`<li[^>]*>\s*(\d+\.\d+)\.\s*([^<]+)</li>`)
	reBloque         = regexp.MustCompile(`<strong>([A-Z])\.\s*([^<]+)</strong>`)
	reApartado       = regexp.MustCompile(`<li[^>]*>\s*(\d+)\.\s*([^<\r\n]+)`)
	reItem           = regexp.MustCompile(`<li[^>]*>([^<]+)</li>`)
)

func CargarCatalogoHTML(rutaHTML string) (*mixamen.Catalogo, error) {
	diccionario, err := cargarDiccionarioDefecto()
	if err != nil {
		return nil, err
	}
	criterios, saberes, err := leerCurriculoHTML(rutaHTML)
	if err != nil {
		return nil, err
	}
	return mixamen.NewCatalogo(criterios, saberes, diccionario)
}

func leerCurriculoHTML(rutaHTML string) ([]mixamen.CriterioEvaluacion, []mixamen.SaberBasico, error) {
	datos, err := os.ReadFile(rutaHTML)
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo leer el currículo %q: %w", rutaHTML, err)
	}

	contenido := string(datos)
	loc := reSeccionSaberes.FindStringIndex(contenido)
	if loc == nil {
		return nil, nil, errors.New("el HTML no contiene la sección de saberes básicos")
	}

	seccionCriterios := contenido[:loc[0]]
	seccionSaberes := contenido[loc[1]:]
	if footerLoc := reFooter.FindStringIndex(seccionSaberes); footerLoc != nil {
		seccionSaberes = seccionSaberes[:footerLoc[0]]
	}

	criterios, err := extraerCriterios(seccionCriterios)
	if err != nil {
		return nil, nil, err
	}

	saberes, err := extraerSaberes(seccionSaberes)
	if err != nil {
		return nil, nil, err
	}

	return criterios, saberes, nil
}

func extraerCriterios(seccionHTML string) ([]mixamen.CriterioEvaluacion, error) {
	coincidencias := reCriterio.FindAllStringSubmatch(seccionHTML, -1)
	if len(coincidencias) == 0 {
		return nil, errors.New("no se encontraron criterios de evaluación en el HTML")
	}

	criterios := make([]mixamen.CriterioEvaluacion, 0, len(coincidencias))
	for _, m := range coincidencias {
		crit, err := mixamen.NewCriterioEvaluacion(m[1], limpiarHTML(m[2]))
		if err != nil {
			return nil, err
		}
		criterios = append(criterios, crit)
	}
	return criterios, nil
}

func extraerSaberes(seccionHTML string) ([]mixamen.SaberBasico, error) {
	var saberes []mixamen.SaberBasico
	var letraBloque, numApartado string
	contadorItem := 0

	for _, linea := range strings.Split(seccionHTML, "\n") {
		if m := reBloque.FindStringSubmatch(linea); m != nil {
			letraBloque = m[1]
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
			saber, err := mixamen.NewSaberBasico(codigo, limpiarHTML(m[1]))
			if err != nil {
				return nil, err
			}
			saberes = append(saberes, saber)
		}
	}

	if len(saberes) == 0 {
		return nil, errors.New("no se encontraron saberes básicos en el HTML")
	}
	return saberes, nil
}

func limpiarHTML(texto string) string {
	return strings.Join(strings.Fields(html.UnescapeString(texto)), " ")
}

package fetcher

import (
	"locator/internal/models"
	"strings"
)

func toFloat64(v interface{}) float64 {
	if v == nil {
		return 0
	}

	f, ok := v.(float64)
	if !ok {
		return 0
	}
	return f
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}

	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func ParsePlanes(resp *OpenSkyResponse) []models.Plane {
	planes := make([]models.Plane, 0, len(resp.States))

	for _, state := range resp.States {
		if len(state) < 11 {
			continue
		}

		plane := models.Plane{
			Icao24:    toString(state[0]),
			Callsign:  toString(state[1]),
			Country:   toString(state[2]),
			Lat:       toFloat64(state[6]),
			Lon:       toFloat64(state[5]),
			Speed:     toFloat64(state[9]),
			Heading:   toFloat64(state[10]),
			Alt:       toFloat64(state[7]),
			Timestamp: int64(toFloat64(state[3])),
		}

		if plane.Icao24 == "" || plane.Lat == 0 || plane.Lon == 0 {
			continue
		}

		planes = append(planes, plane)
	}

	return planes
}

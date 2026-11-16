package models

import (
	"database/sql/driver"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// GeoPoint maps a PostGIS geography(Point,4326) column.
// Value emits EWKT (parsed by PostGIS input function); Scan parses hex EWKB.
type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func NewGeoPoint(lat, lng float64) *GeoPoint {
	return &GeoPoint{Lat: lat, Lng: lng}
}

func (p GeoPoint) GormDataType() string { return "geography(Point,4326)" }

func (p GeoPoint) Value() (driver.Value, error) {
	return fmt.Sprintf("SRID=4326;POINT(%.8f %.8f)", p.Lng, p.Lat), nil
}

func (p *GeoPoint) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var raw string
	switch v := value.(type) {
	case []byte:
		raw = string(v)
	case string:
		raw = v
	default:
		return fmt.Errorf("unsupported type %T for GeoPoint", value)
	}

	// Textual WKT/EWKT form: "SRID=4326;POINT(lng lat)" or "POINT(lng lat)"
	if strings.Contains(raw, "POINT") {
		open := strings.Index(raw, "(")
		closeIdx := strings.Index(raw, ")")
		if open == -1 || closeIdx == -1 {
			return fmt.Errorf("invalid WKT point: %s", raw)
		}
		var lng, lat float64
		if _, err := fmt.Sscanf(raw[open+1:closeIdx], "%f %f", &lng, &lat); err != nil {
			return fmt.Errorf("invalid WKT point coords: %w", err)
		}
		p.Lng, p.Lat = lng, lat
		return nil
	}

	// Hex-encoded EWKB (default PostGIS wire format)
	b, err := hex.DecodeString(raw)
	if err != nil {
		return fmt.Errorf("invalid EWKB hex: %w", err)
	}
	if len(b) < 21 {
		return fmt.Errorf("EWKB too short: %d bytes", len(b))
	}

	var order binary.ByteOrder = binary.BigEndian
	if b[0] == 1 {
		order = binary.LittleEndian
	}
	geomType := order.Uint32(b[1:5])
	offset := 5
	if geomType&0x20000000 != 0 { // SRID flag
		offset += 4
	}
	if geomType&0x0000FFFF != 1 { // 1 = Point
		return fmt.Errorf("EWKB is not a Point (type %d)", geomType&0x0000FFFF)
	}
	if len(b) < offset+16 {
		return fmt.Errorf("EWKB point payload truncated")
	}
	p.Lng = math.Float64frombits(order.Uint64(b[offset : offset+8]))
	p.Lat = math.Float64frombits(order.Uint64(b[offset+8 : offset+16]))
	return nil
}

func (p GeoPoint) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]float64{"lat": p.Lat, "lng": p.Lng})
}

func (p *GeoPoint) UnmarshalJSON(data []byte) error {
	var m struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	p.Lat, p.Lng = m.Lat, m.Lng
	return nil
}

// GeoShape holds a raw PostGIS geography value (e.g. Polygon boundaries)
// without decoding it; it round-trips hex EWKB untouched.
type GeoShape string

func (g GeoShape) GormDataType() string { return "geography" }

func (g GeoShape) Value() (driver.Value, error) {
	if g == "" {
		return nil, nil
	}
	return string(g), nil
}

func (g *GeoShape) Scan(value interface{}) error {
	if value == nil {
		*g = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*g = GeoShape(v)
	case string:
		*g = GeoShape(v)
	default:
		return fmt.Errorf("unsupported type %T for GeoShape", value)
	}
	return nil
}

package models

import "testing"

func TestGeoPointScanEWKB(t *testing.T) {
	// SELECT ST_SetSRID(ST_MakePoint(90.41251234, 23.81031234),4326)::geography
	const ewkb = "0101000020E6100000C65F289A669A564061D827A170CF3740"
	var p GeoPoint
	if err := p.Scan(ewkb); err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if p.Lng < 90.412512 || p.Lng > 90.412513 || p.Lat < 23.810312 || p.Lat > 23.810313 {
		t.Fatalf("wrong coords: lat=%v lng=%v", p.Lat, p.Lng)
	}
}

func TestGeoPointValueEWKT(t *testing.T) {
	v, err := GeoPoint{Lat: 23.81031234, Lng: 90.41251234}.Value()
	if err != nil {
		t.Fatal(err)
	}
	want := "SRID=4326;POINT(90.41251234 23.81031234)"
	if v.(string) != want {
		t.Fatalf("got %q want %q", v, want)
	}
}

func TestGeoPointScanWKT(t *testing.T) {
	var p GeoPoint
	if err := p.Scan("SRID=4326;POINT(90.5 23.7)"); err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if p.Lng != 90.5 || p.Lat != 23.7 {
		t.Fatalf("wrong coords: lat=%v lng=%v", p.Lat, p.Lng)
	}
}

// Package geo resolves an IP address to a country code using an offline,
// first-party database (DB-IP Country Lite). No third-party service is ever
// contacted, so a visitor's IP is never sent anywhere; it is used only to look
// up a two-letter country code and is not stored.
//
// Data: IP Geolocation by DB-IP (https://db-ip.com), CC BY 4.0.
package geo

import (
	"net"

	"github.com/oschwald/maxminddb-golang"
)

// Resolver is nil-safe: a nil *Resolver (or one opened without a database)
// simply returns "" so the caller falls back to a host geo header.
type Resolver struct {
	db *maxminddb.Reader
}

// Open loads the mmdb at path. A missing or unreadable file is not fatal — it
// returns a Resolver whose Country always yields "" (header-only mode).
func Open(path string) *Resolver {
	db, err := maxminddb.Open(path)
	if err != nil {
		return &Resolver{}
	}
	return &Resolver{db: db}
}

// Country returns the uppercase ISO country code for ip, or "" if unknown.
func (r *Resolver) Country(ip string) string {
	if r == nil || r.db == nil {
		return ""
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ""
	}
	var rec struct {
		Country struct {
			ISO string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if err := r.db.Lookup(parsed, &rec); err != nil {
		return ""
	}
	return rec.Country.ISO
}

func (r *Resolver) Close() {
	if r != nil && r.db != nil {
		_ = r.db.Close()
	}
}

package main

import (
	"fmt"
	"log"
	"net/netip"

	"github.com/oschwald/geoip2-golang/v2"
)

// https://db-ip.com/db/download/ip-to-city-lite
func main() {
	db, err := geoip2.Open("/home/antony/development/data/mmdb/GeoLite2-City_20261215/GeoLite2-City.mmdb")
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	ip, err := netip.ParseAddr("69.206.209.219")
	if err != nil {
		log.Fatal(err)
	}
	record, err := db.City(ip)

	if !record.HasData() {
		fmt.Println("No data found for this IP")
		return
	}

	fmt.Printf("country name: %v\n", record.Country.Names.English)
	fmt.Printf("ISO country code: %v\n", record.Country.ISOCode)
	fmt.Printf("subdivision name: %v\n", record.Subdivisions[0].ISOCode)
	fmt.Printf("postal code: %v\n", record.Postal.Code)
	fmt.Printf("city name: %v\n", record.City.Names.English)
	fmt.Printf("Time zone: %v\n", record.Location.TimeZone)
	if record.Location.HasCoordinates() {
		fmt.Printf("Coordinates: %v, %v\n", *record.Location.Latitude, *record.Location.Longitude)
	}
}

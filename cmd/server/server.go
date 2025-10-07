package main

import (
	"log"
	"mini-ads-server/internal/ads"
	"github.com/oschwald/geoip2-golang"
)

func main() {
	geoip, err := geoip2.Open("Path")


	if err != nil {
		log.Fatal(err)
	}

	s := ads.NewServer(geoip)

	if err := s.Listen(); err != nil {
		log.Fatal(err.Error())
	}
}

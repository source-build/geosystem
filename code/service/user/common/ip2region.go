package common

import (
	"log"
	"strings"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

var ip2regionVIndex []byte
var dbPath = "assets/ip2region.xdb"

func InitIp2region() {
	vIndex, err := xdb.LoadVectorIndexFromFile(dbPath)
	if err != nil {
		log.Fatal("msg", "[INIT] Ip2region.", "err", err)
		return
	}
	ip2regionVIndex = vIndex
}

type Ip2regionResult struct {
	Country   string `json:"country"`
	Provinces string `json:"provinces"`
	City      string `json:"city"`
	Internet  string `json:"internet"`
}

func NewIp2region(ip string) (*Ip2regionResult, error) {
	if ip2regionVIndex == nil {
		panic("Please call InitIp2region to initialize it.")
	}

	searcher, err := xdb.NewWithVectorIndex(dbPath, ip2regionVIndex)
	if err != nil {
		log.Fatal("msg", "[INIT] Ip2region.", "err", err)
		return nil, err
	}
	defer searcher.Close()

	region, err := searcher.SearchByStr(ip)
	if err != nil {
		return nil, err
	}

	source := strings.Split(region, "|")
	var country string
	var provinces string
	var city string
	var internet string
	if len(source) > 0 {
		country = source[0]
	}

	if len(source) >= 2 {
		provinces = source[2]
	}

	if len(source) >= 3 {
		city = source[3]
	}

	if len(source) >= 4 {
		internet = source[4]
	}

	return &Ip2regionResult{
		Country:   country,
		Provinces: provinces,
		City:      city,
		Internet:  internet,
	}, nil
}

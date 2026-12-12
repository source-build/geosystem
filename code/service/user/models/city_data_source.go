package models

type CityDataSource struct {
	ID        uint   `gorm:"primarykey" json:"id"`
	Name      string `json:"name,omitempty" gorm:"type:varchar(40);not null;comment:名称"`
	Shortname string `json:"shortname,omitempty" gorm:"type:varchar(40);not null;comment:简称"`
	Leveltype uint8  `json:"leveltype,omitempty" gorm:"type:tinyint;not null;comment:级别:0,中国；1:省 2:市 3:区/县"`
	Citycode  string `json:"citycode,omitempty" gorm:"type:varchar(7);not null;comment:城市代码"`
	Zipcode   string `json:"zipcode,omitempty" gorm:"type:varchar(7);not null;comment:邮政编码"`
	Lng       string `json:"lng,omitempty" gorm:"type:varchar(20);not null;comment:经度"`
	Lat       string `json:"lat,omitempty" gorm:"type:varchar(20);not null;comment:纬度"`
	Pinyin    string `json:"pinyin,omitempty" gorm:"type:varchar(40);not null;comment:拼音"`
}

func (CityDataSource) TableName() string {
	return "city_data_source"
}

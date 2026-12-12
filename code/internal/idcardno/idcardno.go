package idcardno

import (
	"math/rand"
	"regexp"
	"strconv"
	"time"
)

var idNoWeightArray = []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

var idNoCheckCode = "10X98765432"

var idCardNoRegexpPattern = "^([1-9]\\d{7}((0\\d)|(1[0-2]))(([012]\\d)|3[0-1])\\d{3})|([1-9]\\d{5}[1-9]\\d{3}((0\\d)|(1[0-2]))(([012]\\d)|3[0-1])((\\d{4})|\\d{3}[Xx]))$"

type IdCardNoInfo struct {
	IdCardNo    string
	AreaCode    string
	AreaName    string
	BirthDayYMD string
	Age         int
	Sex         int
}

func Validate18IdCardNo(idNo string) bool {
	if len(idNo) != 18 {
		return false
	}

	isMatch, _ := regexp.MatchString(idCardNoRegexpPattern, idNo)
	if !isMatch {
		return false
	}

	return getCheckDigit(idNo) == idNo[17:18]
}

func AutoCreate18IdCardNo() string {
	idNo := ""
	ran := rand.New(rand.NewSource(time.Now().Unix()))
	idNo += areaCodeList[ran.Intn(len(areaCodeList))]
	idNo += RandBirthDay().Format("20060102")
	idNo += strconv.Itoa(ran.Intn(9)+1) + strconv.Itoa(ran.Intn(10))
	idNo += strconv.Itoa(ran.Intn(10))
	idNo += computerCheckDigit(idNo)
	return idNo
}

func Parse18IdCardNoInfo(idNo string) (bool, *IdCardNoInfo) {
	isIdCardNo := Validate18IdCardNo(idNo)
	if !isIdCardNo {
		return false, nil
	}
	return true, &IdCardNoInfo{
		IdCardNo:    idNo,
		AreaCode:    getAreaCode(idNo),
		AreaName:    getAreaName(idNo),
		BirthDayYMD: getBirthDayYMD(idNo),
		Age:         getAge(idNo),
		Sex:         getSex(idNo),
	}
}

func getCheckDigit(idNo string) string {
	data := idNo[0:17]
	s := 0
	for i, _ := range data {
		n, _ := strconv.Atoi(string(data[i]))
		s += n * idNoWeightArray[i]
	}
	y := s % 11
	return idNoCheckCode[y : y+1]
}

func computerCheckDigit(idNo string) string {
	checkSum := 0
	for i := 0; i < 17; i++ {
		n, _ := strconv.Atoi(string(idNo[i]))
		checkSum += ((1 << uint(17-i)) % 11) * n
	}
	checkDigit := (12 - (checkSum % 11)) % 11
	if checkDigit >= 10 {
		return "X"
	} else {
		return strconv.Itoa(checkDigit)
	}
}

func getAreaCode(idNo string) string {
	return idNo[0:6]
}

func getAreaName(idNo string) string {
	return areaNameMap[idNo[0:6]]
}

func getBirthDayYMD(idNo string) string {
	return idNo[6:14]
}

func getAge(idNo string) int {
	return GetAgeByBirthDayYMD(idNo[6:14])
}

func getSex(idNo string) int {
	sex, _ := strconv.Atoi(idNo[16:17])
	return sex % 2
}

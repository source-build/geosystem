package admreq

import "sourcebuild.cn/code/microservices/internal/types"

type CityListRequest struct {
	types.PageRequest
	Name   string `form:"name" validate:"max=32"`
	Pinyin string `form:"pinyin" validate:"max=128"`
	Status int8   `form:"status" validate:"omitempty,oneof=1 2"`
	Code   int64  `form:"code" validate:"omitempty"`
}

type CityAddRequest struct {
	Name         string `form:"name" json:"name" validate:"required,max=32"`
	Abbreviation string `form:"abbreviation" json:"abbreviation" validate:"required,max=32"`
	FullName     string `form:"full_name" json:"full_name" validate:"required,max=128"`
	Pinyin       string `form:"pinyin" json:"pinyin" validate:"required,max=128"`
	Code         int64  `form:"code" json:"code" validate:"required"`
	VoteCount    int64  `form:"vote_count" json:"vote_count" validate:"omitempty,min=0"`
	Status       int8   `form:"status" json:"status" validate:"required,oneof=1 2"`
	Default      int8   `form:"default" json:"default" validate:"omitempty,oneof=0 1"`
}

type CityEditRequest struct {
	Id           uint   `form:"id" json:"id" validate:"required"`
	Name         string `form:"name" json:"name" validate:"required,max=32"`
	Abbreviation string `form:"abbreviation" json:"abbreviation" validate:"required,max=32"`
	FullName     string `form:"full_name" json:"full_name" validate:"required,max=128"`
	Pinyin       string `form:"pinyin" json:"pinyin" validate:"required,max=128"`
	Code         int64  `form:"code" json:"code" validate:"required"`
	VoteCount    int64  `form:"vote_count" json:"vote_count" validate:"omitempty,min=0"`
	Status       int8   `form:"status" json:"status" validate:"required,oneof=1 2"`
	Default      int8   `form:"default" json:"default" validate:"omitempty,oneof=0 1"`
}

type CityUpdateStatusRequest struct {
	Id     uint `form:"id" json:"id" validate:"required"`
	Status int8 `form:"status" json:"status" validate:"required,oneof=1 2"`
}

type CitySetDefaultRequest struct {
	Id uint `form:"id" json:"id" validate:"required"`
}

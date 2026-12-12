package fsdir

import "path"

type StaticResourceDir struct {
	base string
}

func NewStaticResourceDir() StaticResourceDir {
	return StaticResourceDir{
		base: "static",
	}
}

func (c StaticResourceDir) Base() string {
	return c.base
}

func (c StaticResourceDir) StaticPublicDirPath() string {
	return path.Join(c.base, "public")
}

func (c StaticResourceDir) AppStaticDirPath() string {
	return path.Join(c.base, "app")
}

func (c StaticResourceDir) AdmStaticDirPath() string {
	return path.Join(c.base, "m")
}

func (c StaticResourceDir) UserStaticDirPath() string {
	return path.Join(c.base, "u")
}

func (c StaticResourceDir) MerchantStaticDirPath() string {
	return path.Join(c.base, "c")
}

func (c StaticResourceDir) MerchantPosterStaticDirPath() string {
	return path.Join(c.base, "c", "poster")
}

func (c StaticResourceDir) MerchantLicenseStaticDirPath() string {
	return path.Join(c.base, "c", "license")
}

func (c StaticResourceDir) MerchantImageStaticDirPath() string {
	return path.Join(c.base, "c", "image")
}

func (c StaticResourceDir) AvatarStaticDirPath() string {
	return path.Join(c.base, "a")
}

func (c StaticResourceDir) CooperationLocationStaticDirPath() string {
	return path.Join(c.base, "cl")
}

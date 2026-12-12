package models

type SiteProject struct{}

func (SiteProject) TableName() string { return "sourcebuild-geo-site-project" }

type SiteRevision struct{}

func (SiteRevision) TableName() string { return "sourcebuild-geo-site-revision" }

type SiteBuild struct{}

func (SiteBuild) TableName() string { return "sourcebuild-geo-site-build" }

type SiteArtifact struct{}

func (SiteArtifact) TableName() string { return "sourcebuild-geo-site-artifact" }

type SiteCityStation struct{}

func (SiteCityStation) TableName() string { return "sourcebuild-geo-site-city-station" }

type SiteArticle struct{}

func (SiteArticle) TableName() string { return "sourcebuild-geo-site-article" }

package types

import "github.com/Masterminds/semver/v3"

// +kubebuilder:object:generate=true
type Version struct {
	Name    string `json:"name"`
	Version SemVer `json:"version"`
}

// +kubebuilder:object:generate=true
type SemVer string

func (s SemVer) Equal(o SemVer) bool {
	return semver.MustParse(string(s)).Equal(semver.MustParse(string(o)))
}

func (s SemVer) GreaterThan(o SemVer) bool {
	return semver.MustParse(string(s)).GreaterThan(semver.MustParse(string(o)))
}

func (s SemVer) GreaterThanEqual(o SemVer) bool {
	return semver.MustParse(string(s)).GreaterThanEqual(semver.MustParse(string(o)))
}

func (s SemVer) LessThan(o SemVer) bool {
	return semver.MustParse(string(s)).LessThan(semver.MustParse(string(o)))
}

func (s SemVer) LessThanEqual(o SemVer) bool {
	return semver.MustParse(string(s)).LessThanEqual(semver.MustParse(string(o)))
}

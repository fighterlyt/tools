package gorm

import (
	"errors"
	"strings"

	rawGorm "gorm.io/gorm"
)

func IsGormDuplicateErr(err error, indexName string) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()

	return strings.Contains(errMsg, `Duplicate entry`) && strings.Contains(errMsg, indexName)
}

func IsGormRealError(err error, excludes ...error) error {
	if err == nil {
		return nil
	}

	excludes = append(excludes, rawGorm.ErrRecordNotFound)

	for _, exclude := range excludes {
		if errors.Is(err, exclude) {
			return nil
		}
	}

	return err
}

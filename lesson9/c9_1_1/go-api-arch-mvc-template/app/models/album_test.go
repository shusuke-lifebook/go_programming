package models_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"go-api-arch-mvc-template/app/models"
	"go-api-arch-mvc-template/pkg/tester"
)

type AlbumTestSuite struct {
	tester.DBSQLiteSuite
	originalDB *gorm.DB
}

func TestAlbumTestSuite(t *testing.T) {
	suite.Run(t, new(AlbumTestSuite))
}

func (suite *AlbumTestSuite) SetupSuite() {
	suite.DBSQLiteSuite.SetupSuite()
	suite.originalDB = models.DB
}

func (suite *AlbumTestSuite) AfterTest(suiteName, testName string) {
	models.DB = suite.originalDB
}

func Str2time(t string) time.Time {
	parseTime, _ := time.Parse("2006-01-02", t)
	return parseTime
}

func (suite *AlbumTestSuite) TestAlbum() {

}

func (suite *AlbumTestSuite) TestAlbumMarshal() {

}

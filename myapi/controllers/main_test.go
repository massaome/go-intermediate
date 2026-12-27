package controllers_test

import (
	"testing"

	"github.com/massaome/go-intermediate/myapi/controllers"
	"github.com/massaome/go-intermediate/myapi/controllers/testdata"
)

var aCon *controllers.ArticleController

func TestMain(m *testing.M) {
	ser := testdata.NewServiceMock()
	aCon = controllers.NewArticleController(ser)

	m.Run()
}

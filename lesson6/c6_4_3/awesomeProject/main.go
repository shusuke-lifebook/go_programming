package main

import (
	"fmt"

	"github.com/markcheno/go-quote"
	_ "github.com/markcheno/go-talib"
)

func main() {
	// spy, _ := quote.NewQuoteFromYahoo("spy", "2016-01-01", "2016-04-01", quote.Daily, true)
	spy := quote.NewQuote("spy", 3)
	spy.Close = []float64{100.0, 101.5, 102.0}
	fmt.Println(spy.CSV())
	// rsi2 := talib.Rsi(spy.Close, 2)
	// fmt.Println(rsi2)
}

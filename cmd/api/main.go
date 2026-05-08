package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	normalization := &Normalization{
		MaxAmount:            1000,
		MaxInstallments:      12,
		AmountVsAvgRatio:     10,
		MaxMinutes:           1440,
		MaxKm:                1000,
		MaxTxCount24H:        20,
		MaxMerchantAvgAmount: 10000,
	}

	mccRisk := &MccRisk{
		MCC5411: 0.15,
		MCC5812: 0.30,
		MCC5912: 0.20,
		MCC5944: 0.45,
		MCC7801: 0.80,
		MCC7802: 0.75,
		MCC7995: 0.85,
		MCC4511: 0.35,
		MCC5311: 0.25,
		MCC5999: 0.50,
	}

	logger := slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}),
	)

	logger.Info("Logger and Config Created")
	gin.SetMode(gin.DebugMode)
	r := gin.New()

	r.GET("health", health)

	s := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	s.ListenAndServe()
}

type Normalization struct {
	MaxAmount            int
	MaxInstallments      int
	AmountVsAvgRatio     int
	MaxMinutes           int
	MaxKm                int
	MaxTxCount24H        int
	MaxMerchantAvgAmount int
}

type MccRisk struct {
	MCC5411 float64
	MCC5812 float64
	MCC5912 float64
	MCC5944 float64
	MCC7801 float64
	MCC7802 float64
	MCC7995 float64
	MCC4511 float64
	MCC5311 float64
	MCC5999 float64
}

type 

func health(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

package middleware

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func Logger(logger *zap.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		err := c.Next()
		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
			zap.Int("status", c.Response().StatusCode()),
		}
		if err != nil {
			fields = append(fields, zap.Error(err))
		}
		if c.Response().StatusCode() >= 500 {
			logger.Error("request", fields...)
		} else {
			logger.Info("request", fields...)
		}
		return err
	}
}

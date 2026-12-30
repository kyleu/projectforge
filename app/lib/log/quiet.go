package log

import (
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
)

type quietEncoder struct {
	zapcore.Encoder
	pool      buffer.Pool
	listeners []ListenerFunc
}

func createQuietEncoder(cfg zapcore.EncoderConfig, fns ...ListenerFunc) *quietEncoder {
	return &quietEncoder{Encoder: zapcore.NewJSONEncoder(cfg), pool: buffer.NewPool(), listeners: fns}
}

func (e *quietEncoder) Clone() zapcore.Encoder {
	return &quietEncoder{Encoder: e.Encoder.Clone(), pool: e.pool}
}

func (e *quietEncoder) EncodeEntry(entry zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	go sendToListeners(e.listeners, entry, fields)
	return e.pool.Get(), nil
}

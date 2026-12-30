package log

import (
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
)

type simpleEncoder struct {
	zapcore.Encoder
	pool      buffer.Pool
	listeners []ListenerFunc
}

func createSimpleEncoder(cfg zapcore.EncoderConfig, fns ...ListenerFunc) *simpleEncoder {
	return &simpleEncoder{Encoder: zapcore.NewJSONEncoder(cfg), pool: buffer.NewPool(), listeners: fns}
}

func (e *simpleEncoder) Clone() zapcore.Encoder {
	return &simpleEncoder{Encoder: e.Encoder.Clone(), pool: e.pool}
}

func (e *simpleEncoder) EncodeEntry(entry zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	go sendToListeners(e.listeners, entry, fields)
	ret := e.pool.Get()
	m := levelToColor[entry.Level.String()].Add(entry.Message)
	ret.AppendString(m)
	ret.AppendByte('\n')
	return ret, nil
}

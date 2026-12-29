package database

import (
	"sync"

	"github.com/pkg/errors"

	"{{{ .Package }}}/app/util"
)

var (
	serviceRegistry   = map[string]*Service{}
	serviceRegistryMu = sync.Mutex{}
)

func register(s *Service, logger util.Logger) {
	serviceRegistryMu.Lock()
	defer serviceRegistryMu.Unlock()
	if _, ok := serviceRegistry[s.Key]; ok {
		logger.Warnf("double registration for database [%s]", s.Key)
	}
	serviceRegistry[s.Key] = s
}

func unregister(s *Service) {
	serviceRegistryMu.Lock()
	defer serviceRegistryMu.Unlock()
	if serviceRegistry[s.Key] == s {
		delete(serviceRegistry, s.Key)
	}
}

func RegistryGet(key string) (*Service, error) {
	serviceRegistryMu.Lock()
	defer serviceRegistryMu.Unlock()
	ret, ok := serviceRegistry[key]
	if !ok {
		return nil, errors.Errorf("no database registered with key [%s]", key)
	}
	return ret, nil
}

func RegistryKeys() []string {
	serviceRegistryMu.Lock()
	defer serviceRegistryMu.Unlock()
	return util.MapKeysSorted(serviceRegistry)
}

// Package memory
package memory

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"sync"
	"time"

	discovery "movieexample.com/pkg/dicovery"
)

type Registry struct {
	sync.RWMutex
	serviceAddrs map[string]map[string]*serviceInstance
}

type serviceInstance struct {
	hostPort   string
	lastActive time.Time
}

func New() *Registry {
	return &Registry{
		serviceAddrs: map[string]map[string]*serviceInstance{},
	}
}

func (r *Registry) Register(ctx context.Context, instanceID string, serviceName string, hostPort string) error {
	r.Lock()
	defer r.Unlock()

	if _, ok := r.serviceAddrs[serviceName]; !ok {
		r.serviceAddrs[serviceName] = map[string]*serviceInstance{}
	}

	r.serviceAddrs[serviceName][instanceID] = &serviceInstance{
		lastActive: time.Now(),
		hostPort:   hostPort,
	}

	return nil
}

func (r *Registry) Deregister(ctx context.Context, instanceID string, serviceName string) error {
	r.Lock()
	defer r.Unlock()

	if _, ok := r.serviceAddrs[serviceName][instanceID]; !ok {
		return nil
	}

	delete(r.serviceAddrs[serviceName], instanceID)

	return nil
}

func (r *Registry) ServiceAddresses(ctx context.Context, serviceName string) ([]string, error) {
	r.Lock()
	defer r.Unlock()

	if _, ok := r.serviceAddrs[serviceName]; !ok {
		return nil, discovery.ErrNotFound
	}

	var res []string

	for instanceID, i := range r.serviceAddrs[serviceName] {
		if !i.lastActive.Before(time.Now().Add(-5 * time.Second)) {
			res = append(res, i.hostPort)
		} else {
			log.Println("Skipping " + instanceID + " of service " + serviceName + " as it is not active")
		}
	}

	return res, nil
}

func (r *Registry) RandomServiceAddress(ctx context.Context, serviceName string) (string, error) {
	services, err := r.ServiceAddresses(ctx, serviceName)
	if err != nil {
		return "", err
	}

	return services[rand.Intn(len(services))], nil
}

func (r *Registry) ReportHealthyState(ctx context.Context, serviceName, instanceID string) error {
	r.Lock()
	defer r.Unlock()

	if _, ok := r.serviceAddrs[serviceName]; !ok {
		return errors.New("service is not registered yet")
	}

	if _, ok := r.serviceAddrs[serviceName][instanceID]; !ok {
		return errors.New("service instance of this id is not registered yet")
	}

	r.serviceAddrs[serviceName][instanceID].lastActive = time.Now()

	return nil
}

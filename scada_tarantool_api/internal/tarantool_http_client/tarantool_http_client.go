package tarantool_http_client

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
	"net/http"
	"scada_tarantool_api/internal/models"
	"scada_tarantool_api/internal/utils"
	"sync"
	"time"
)

var (
	ReadonlyNode = errors.New("node is readonly")
)

func GetTarantoolHTTPClient(fileName string) func(ctx context.Context) TarantoolHTTPClient {
	return func(ctx context.Context) TarantoolHTTPClient {
		cfg, err := utils.ParseTarantoolConfig(fileName)
		if err != nil {
			logrus.Panicf("can't parse tarantool config (http), err: %v", err)
			return nil
		}
		var connConfig models.TarantoolCfg
		connConfig = *cfg

		if connConfig.IsLeaderOnly == nil {
			logrus.Panic("field IsLeaderOnly has to be setup")
			return nil
		}
		if len(connConfig.Configs) == 0 {
			logrus.Panic("field Configs has to be setup")
			return nil
		}

		connMap := make(map[models.TarantoolConfig]struct{})
		for idx := range connConfig.Configs {
			connMap[connConfig.Configs[idx]] = struct{}{}
		}

		wrapper := &tarantoolHTTPClient{
			ctx:          ctx,
			mu:           &sync.RWMutex{},
			isLeaderOnly: *connConfig.IsLeaderOnly,
			configs:      connMap,
			resty:        resty.New().SetTimeout(time.Second),
		}
		connect(wrapper)
		go keepAliveConnect(wrapper)

		return wrapper
	}
}

type TarantoolHTTPClient interface {
	Call(query string, args interface{}) (int, []byte, error)
}

type tarantoolHTTPClient struct {
	ctx                 context.Context
	mu                  *sync.RWMutex
	leaderTarantoolURL  string
	leaderMonitoringURL string
	isLeaderOnly        bool
	configs             map[models.TarantoolConfig]struct{}
	resty               *resty.Client
}

func (t *tarantoolHTTPClient) Call(query string, args interface{}) (int, []byte, error) {
	t.mu.RLock()
	tarantoolHost := t.leaderTarantoolURL
	t.mu.RUnlock()
	resp, err := t.resty.R().SetBody(args).Post(tarantoolHost + query)
	if err != nil {
		return t.recall(query, args)
	}

	if !resp.IsSuccess() {
		switch resp.StatusCode() {
		case http.StatusConflict:
			return t.recall(query, args)
		default:
			if !resp.IsSuccess() {
				return resp.StatusCode(), resp.Body(), fmt.Errorf("host:%s status:%s body:%s", tarantoolHost, resp.Status(), string(resp.Body()))
			}
			return resp.StatusCode(), resp.Body(), nil
		}
	}

	return resp.StatusCode(), resp.Body(), err
}

func (t *tarantoolHTTPClient) recall(query string, args interface{}) (int, []byte, error) {
	connect(t)
	t.mu.RLock()
	tarantoolHost := t.leaderTarantoolURL
	t.mu.RUnlock()
	resp, err := t.resty.R().SetBody(args).Post(tarantoolHost + query)
	if err != nil {
		return 0, nil, err
	}
	if resp.StatusCode() == http.StatusConflict {
		return resp.StatusCode(), resp.Body(), fmt.Errorf("host:%s %w", tarantoolHost, ReadonlyNode)
	}
	if !resp.IsSuccess() {
		return resp.StatusCode(), resp.Body(), fmt.Errorf("host:%s status:%s body:%s", tarantoolHost, resp.Status(), string(resp.Body()))
	}
	return resp.StatusCode(), resp.Body(), nil
}

func keepAliveConnect(tarantool *tarantoolHTTPClient) {
	const loopTimeout = time.Second * 5
	ticker := time.NewTicker(loopTimeout)
	var timeNow time.Time
	for {
		select {
		case <-ticker.C:
			tarantool.mu.Lock()
			leaderMonitoringURL := tarantool.leaderMonitoringURL
			tarantool.mu.Unlock()
			if len(leaderMonitoringURL) != 0 && checkHost(tarantool.resty, tarantool.isLeaderOnly, tarantool.leaderMonitoringURL) {
				continue
			}
			connect(tarantool)
			timeNow = time.Now()
		case <-tarantool.ctx.Done():
			logrus.WithFields(logrus.Fields{
				"time": timeNow.String(),
			}).Debug("finish recall")
			return
		}
	}
}

func checkHost(client *resty.Client, isLeaderOnly bool, url string) bool {
	resp, err := client.R().Get(url)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"URL": url,
		}).Debug("leader host is not accessible")
		return false
	}

	if isLeaderOnly && string(resp.Body()) != "leader" {
		return false
	}
	return true
}

func connect(t *tarantoolHTTPClient) {
	const (
		hostError = time.Millisecond * 300
	)
	for i := 0; i < 3; i++ {
		for config := range t.configs {
			resp, err := t.resty.R().Get(config.MonitoringURL)
			if err != nil {
				logrus.WithFields(logrus.Fields{
					"url": config.TarantoolURL,
				}).Debug("hostNoAccess error:", err)
				time.Sleep(time.Millisecond)
				continue
			}
			if t.isLeaderOnly && string(resp.Body()) != "leader" {
				logrus.WithFields(logrus.Fields{
					"url":  config.MonitoringURL,
					"resp": string(resp.Body()),
				}).Debug("Not leader")
				time.Sleep(hostError)
				continue
			}

			t.mu.Lock()
			t.leaderTarantoolURL = config.TarantoolURL
			t.leaderMonitoringURL = config.MonitoringURL
			t.mu.Unlock()
			return
		}
	}
}

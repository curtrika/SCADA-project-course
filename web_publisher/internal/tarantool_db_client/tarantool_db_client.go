package tarantool_db_client

import (
	"context"
	"github.com/go-resty/resty/v2"
	"sync"
	"time"
	"web_publisher/internal/models"
	"web_publisher/internal/utils"

	"github.com/sirupsen/logrus"
	"github.com/tarantool/go-tarantool"
)

func GetTarantoolDBClientByKey(fileName string) func(ctx context.Context, isLeader bool) TarantoolDBClient {
	return func(ctx context.Context, isLeader bool) TarantoolDBClient {
		cfg, err := utils.ParseTarantoolConfig(fileName)
		if err != nil {
			logrus.Panicf("can't parse tarantool config (db), err: %v", err)
			return nil
		}
		var connConfig models.TarantoolCfg
		connConfig = *cfg
		if isLeader {
			connConfig.IsLeaderOnly = &isLeader
		}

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

		wrapper := &tarantoolWrap{
			ctx:          ctx,
			mu:           &sync.RWMutex{},
			isLeaderOnly: *connConfig.IsLeaderOnly,
			configs:      connMap,
			resty:        resty.New().SetTimeout(time.Second),
			muConnecting: &sync.Mutex{},
		}
		go wrapper.finishWork()
		connect(wrapper, time.Now())
		go keepAliveConnect(wrapper)

		return wrapper
	}
}

type TarantoolDBClient interface {
	Call(functionName string, args interface{}) (resp *tarantool.Response, err error)
	CallWithOutput(functionName string, args interface{}, want interface{}) error
}

type tarantoolWrap struct {
	ctx           context.Context
	mu            *sync.RWMutex
	connectingDt  *time.Time
	muConnecting  *sync.Mutex
	currentLeader string
	conn          *tarantool.Connection
	isLeaderOnly  bool
	configs       map[models.TarantoolConfig]struct{}
	resty         *resty.Client
}

func (t *tarantoolWrap) Call(functionName string, args interface{}) (*tarantool.Response, error) {
	t.mu.RLock()
	conn := t.conn
	t.mu.RUnlock()
	resp, err := conn.Call(functionName, args)
	if err != nil {
		switch v := err.(type) {
		case tarantool.ClientError:
			if v.Code == tarantool.ErrConnectionClosed {
				connect(t, time.Now())
				t.mu.RLock()
				conn := t.conn
				t.mu.RUnlock()
				return conn.Call(functionName, args)
			}
		case tarantool.Error:
			if v.Code == tarantool.ErrReadonly {
				connect(t, time.Now())
				t.mu.RLock()
				conn := t.conn
				t.mu.RUnlock()
				return conn.Call(functionName, args)
			}
			if v.Code == tarantool.ErrTransactionConflict {
				// retry call func
				const (
					retry = 2 * time.Second
				)
				time.Sleep(retry)
				return conn.Call(functionName, args)
			}
		}
		return nil, err
	}
	return resp, nil
}

func (t *tarantoolWrap) CallWithOutput(functionName string, args interface{}, want interface{}) error {
	t.mu.RLock()
	conn := t.conn
	t.mu.RUnlock()
	err := conn.Call17Typed(functionName, args, want)
	if err != nil {
		switch v := err.(type) {
		case tarantool.ClientError:
			if v.Code == tarantool.ErrConnectionClosed {
				connect(t, time.Now())
				t.mu.RLock()
				conn := t.conn
				t.mu.RUnlock()
				return conn.Call17Typed(functionName, args, want)
			}
		case tarantool.Error:
			if v.Code == tarantool.ErrReadonly {
				connect(t, time.Now())
				t.mu.RLock()
				conn := t.conn
				t.mu.RUnlock()
				return conn.Call17Typed(functionName, args, want)
			}
			if v.Code == tarantool.ErrTransactionConflict {
				// retry call func
				const (
					retry = 2 * time.Second
				)
				time.Sleep(retry)
				return conn.Call17Typed(functionName, args, want)
			}
		}
		return err
	}
	return nil
}

func (t *tarantoolWrap) finishWork() {
	<-t.ctx.Done()
	t.mu.Lock()
	closeErr := t.conn.Close()
	var s string
	if closeErr != nil {
		s = closeErr.Error()
	}
	logrus.WithFields(logrus.Fields{
		"err": s,
	}).Debug("close conn")
}

func keepAliveConnect(tarantool *tarantoolWrap) {
	const loopTimeout = time.Second * 5
	ticker := time.NewTicker(loopTimeout)
	for {
		select {
		case <-ticker.C:
			tarantool.mu.Lock()
			leaderURL := tarantool.currentLeader
			tarantool.mu.Unlock()
			if len(leaderURL) != 0 && checkHost(tarantool.resty, tarantool.isLeaderOnly, tarantool.currentLeader) {
				continue
			}
			connect(tarantool, time.Now())
		case <-tarantool.ctx.Done():
			logrus.Debug("finish reconnect to tarantool")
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

func connect(t *tarantoolWrap, callTime time.Time) {
	t.muConnecting.Lock()
	defer t.muConnecting.Unlock()
	if t.connectingDt != nil && callTime.Before(*t.connectingDt) {
		return
	}
	const (
		sleepTime = time.Millisecond * 300
	)

	for i := 0; i < 3; i++ {
		for config := range t.configs {
			resp, err := t.resty.R().Get(config.MonitoringURL)
			if err != nil {
				logrus.WithFields(logrus.Fields{
					"url": config.TarantoolURL,
				}).Debug("host error:", err)
				time.Sleep(sleepTime)
				continue
			}
			if t.isLeaderOnly && string(resp.Body()) != "leader" {
				logrus.WithFields(logrus.Fields{
					"url":  config.MonitoringURL,
					"resp": string(resp.Body()),
				}).Debug("Not leader")
				time.Sleep(sleepTime)
				continue
			}

			opts := tarantool.Opts{User: config.Login, Pass: config.Password}
			conn, err := tarantool.Connect(config.TarantoolURL, opts)
			if err != nil {
				logrus.Debug("Connection refused:", err)
				time.Sleep(time.Second)
				continue
			}

			if t.conn != nil && t.conn.ConnectedNow() {
				err = t.conn.Close()
				logrus.Debug("t.conn.Close():", err)
			}

			t.mu.Lock()
			t.currentLeader = config.MonitoringURL
			t.conn = conn
			t.connectingDt = &callTime
			t.mu.Unlock()
			return
		}
	}
}

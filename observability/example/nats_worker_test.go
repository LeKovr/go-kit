package main

import (
	"context"
	"errors"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

func TestWorkerRejectsInvalidDBTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		cfg := Config{DB: DBConfig{Timeout: timeout}}
		if err := runNATSWorker(t.Context(), cfg, nil); err == nil || err.Error() != "DB_TIMEOUT must be positive" {
			t.Errorf("DB_TIMEOUT=%v: got %v", timeout, err)
		}
	}
}

func TestNATSDrain(t *testing.T) {
	for _, scenario := range []string{"graceful", "rejected reply", "timeout", "zero"} {
		t.Run(scenario, func(t *testing.T) {
			publishReply := scenario == "graceful" || scenario == "rejected reply"
			opts := &natsserver.Options{Host: "127.0.0.1", Port: -1, NoLog: true, NoSigs: true, NoSystemAccount: true}
			if scenario == "rejected reply" {
				opts.NoAuthUser = "worker"
				opts.Users = []*natsserver.User{{
					Username:    "worker",
					Permissions: &natsserver.Permissions{Publish: &natsserver.SubjectPermission{Deny: []string{"completed"}}},
				}}
			}
			broker, err := natsserver.NewServer(opts)
			if err != nil {
				t.Fatal(err)
			}
			broker.Start()
			t.Cleanup(broker.Shutdown)
			if !broker.ReadyForConnections(time.Second) {
				t.Fatal("broker not ready")
			}
			client, err := nats.Connect(broker.ClientURL())
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()

			completed, err := client.SubscribeSync("completed")
			if err != nil {
				t.Fatal(err)
			}

			grace := time.Second
			if scenario == "timeout" {
				grace = 30 * time.Millisecond
			}
			if scenario == "zero" {
				grace = 0
			}
			type key struct{}
			ctx, cancel := context.WithCancel(context.WithValue(context.Background(), key{}, "value"))
			defer cancel()
			started, released, canceled := make(chan struct{}), make(chan struct{}), make(chan struct{})
			workerConn := make(chan *nats.Conn, 1)
			handlerError := make(chan error, 1)
			done := make(chan error, 1)
			go func() {
				done <- runNATSSubscription(ctx, NATSConfig{URL: broker.ClientURL(), Timeout: time.Second, GracePeriod: grace}, func(callbackCtx context.Context, conn *nats.Conn) nats.MsgHandler {
					if scenario == "rejected reply" {
						// Deliver the broker error only after Close, independently of scheduling.
						closed := conn.StatusChanged(nats.CLOSED)
						report := conn.ErrorHandler()
						conn.SetErrorHandler(func(nc *nats.Conn, sub *nats.Subscription, err error) {
							<-closed
							report(nc, sub, err)
						})
					}
					workerConn <- conn
					return func(msg *nats.Msg) {
						close(started)
						if callbackCtx.Value(key{}) != "value" {
							handlerError <- errors.New("context value lost")
						}
						if publishReply {
							<-released
							if callbackCtx.Err() != nil {
								handlerError <- errors.New("callback canceled during drain")
							}
							if err := conn.Publish("completed", []byte("ok")); err != nil {
								handlerError <- err
							}
						} else {
							<-callbackCtx.Done()
							close(canceled)
							<-released // Prove the worker waits for callback cleanup before returning.
						}
					}
				})
			}()
			conn := <-workerConn
			waitCondition(t, func() bool { return broker.NumSubscriptions() == 2 })
			if err := client.Publish(natsSubject, []byte("calculate")); err != nil {
				t.Fatal(err)
			}
			if err := client.FlushTimeout(time.Second); err != nil {
				t.Fatal(err)
			}
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("callback did not start")
			}
			cancel()
			if publishReply {
				waitCondition(t, func() bool { return broker.NumSubscriptions() == 1 })
			} else {
				select {
				case <-canceled:
				case <-time.After(time.Second):
					t.Fatal("callback not canceled")
				}
			}
			select {
			case err := <-done:
				t.Fatalf("returned before callback finished: %v", err)
			default:
			}
			close(released)
			select {
			case err := <-done:
				if scenario == "rejected reply" {
					if !errors.Is(err, nats.ErrPermissionViolation) {
						t.Fatalf("rejected publication error = %v", err)
					}
				} else if scenario == "timeout" {
					if !errors.Is(err, context.DeadlineExceeded) {
						t.Fatalf("timeout error = %v", err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("worker did not finish")
			}
			select {
			case err := <-handlerError:
				t.Fatal(err)
			default:
			}
			if scenario == "graceful" {
				msg, err := completed.NextMsg(time.Second)
				if err != nil {
					t.Fatal(err)
				}

				if string(msg.Data) != "ok" {
					t.Fatalf("completion = %q, want ok", msg.Data)
				}
			}

			if !conn.IsClosed() {
				t.Fatal("connection left open")
			}
		})
	}
}

func TestNATSRejectedStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	never := func(context.Context, *nats.Conn) nats.MsgHandler { t.Fatal("handler initialized"); return nil }
	if err := runNATSSubscription(ctx, NATSConfig{URL: "bad://address"}, never); err != nil {
		t.Fatal(err)
	}
	if err := runNATSSubscription(context.Background(), NATSConfig{URL: "bad://address", GracePeriod: -1}, never); err == nil {
		t.Fatal("negative grace accepted")
	}
}

func waitCondition(t *testing.T, condition func() bool) {
	t.Helper()
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for !condition() {
		select {
		case <-ticker.C:
		case <-timer.C:
			t.Fatal("condition not reached")
		}
	}
}

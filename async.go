package async

import "github.com/go-redis/redis/v7"

const (
	queuePrefix = "asynq:queues:"
	scheduled   = "asynq:scheduled"
)

type Client struct {
	rdb *redis.Client
}

type Task struct {
	Handler string
	Args    []interface{}
}

type delayedTask struct {
	ID    string
	Queue string
	Task  *Task
}

type RedisOpt struct {
	Addr     string
	Password string
}

func NewClient(opt *RedisOpt) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     opt.Addr,
		Password: opt.Password,
	})
	return &Client{rdb: rdb}
}

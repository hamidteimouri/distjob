package distjob

type DistributedLock interface {
	TryLock(key string) (bool, error)
	Unlock(key string) error
}

package queue

type Job struct {
	ID int
	Data string
}

type Queue struct {
	Jobs chan Job
}

func NewQueue(buff int) *Queue {
	return &Queue{
	Jobs: make(chan Job, buff),
	}
}

func (q *Queue) Add(job Job) {
	q.Jobs <- job
}

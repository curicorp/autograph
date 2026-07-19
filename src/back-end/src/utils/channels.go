package utils

import (
	"backend/types"
	"container/list"
)

type UnboundedChan struct {
	Input  chan<- types.BackendEvent
	Output <-chan types.BackendEvent
	closer chan struct{}
}

func NewUnboundedChan() *UnboundedChan {
	in := make(chan types.BackendEvent)
	out := make(chan types.BackendEvent)
	closer := make(chan struct{})

	go func() {
		queue := list.New()

		for {
			var outCh chan types.BackendEvent
			var curVal types.BackendEvent

			if queue.Len() > 0 {
				outCh = out
				curVal = queue.Front().Value.(types.BackendEvent)
			}

			select {
			// nonblocking channel since we just immediately add the value onto a linked list
			case item, ok := <-in:
				if !ok {
					for queue.Len() > 0 {
						out <- queue.Remove(queue.Front()).(types.BackendEvent)
					}
				} else {
					queue.PushBack(item)
				}
			// blocking channel since it can only process as fast as the outCh
			case outCh <- curVal:
				queue.Remove(queue.Front())
			case <-closer:
				close(out)
				return

			}
		}
	}()

	return &UnboundedChan{
		Input:  in,
		Output: out,
		closer: closer,
	}
}

func (uc *UnboundedChan) Close() {
	close(uc.closer)
}

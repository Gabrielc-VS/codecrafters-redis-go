package main

import (
	"sync"
)

type Task struct {
	MainTask   func()
	Callback   func()
	isBlocking bool
}

type EventLoop struct {
	mainTasks chan Task
	taskQueue chan Task
	stop      chan bool
}

func EventLoopAdd(eventLoop *EventLoop, task *Task) {
	eventLoop.mainTasks <- *task
}

func AddtoTaskQueue(eventloop *EventLoop, task *Task) {
	eventloop.taskQueue <- *task
}

func stopEventLoop(eventloop *EventLoop) {
	eventloop.stop <- true
}

func initEventLoop(eventLoop *EventLoop, workerPoolSize int) *sync.WaitGroup {
	var wg sync.WaitGroup

	wg.Add(1)

	workerPool := make(chan struct{}, workerPoolSize)

	go func() {
		defer wg.Done()

		for {
			select {
			case task := <-eventLoop.mainTasks:
				if task.isBlocking {
					workerPool <- struct{}{} //acquire worker from pool, blocks if can't add

					go func() {
						defer func() {
							<-workerPool //release task once done
						}()

						task.MainTask()
						if task.Callback != nil {
							AddtoTaskQueue(eventLoop, &Task{
								MainTask: task.Callback,
							})
						}
					}()

				} else {
					task.MainTask()
				}
			case task := <-eventLoop.taskQueue:
				task.MainTask()

			case stop := <-eventLoop.stop:
				if stop {
					return
				}
			}

		}
	}()

	//allow tracking of goroutine completion
	return &wg
}

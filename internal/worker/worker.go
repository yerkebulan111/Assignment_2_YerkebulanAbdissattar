package worker

import (
	"log"
	"time"

	"Assignment_2_YerkebulanAbdissattar/internal/store"
)

type Worker struct {
	store    *store.Store[string, string]
	stopChan chan struct{}
	done     chan struct{}
}

func NewWorker(s *store.Store[string, string]) *Worker {
	return &Worker{
		store:    s,
		stopChan: make(chan struct{}),
		done:     make(chan struct{}),
	}
}

func (w *Worker) Start() {
	go w.run()
}

func (w *Worker) run() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	defer close(w.done)

	log.Println("Background worker started")

	for {
		select {
		case <-ticker.C:
			w.printStats()
		case <-w.stopChan:
			log.Println("Background worker stopping")
			return
		}
	}
}

func (w *Worker) printStats() {
	keyCount := w.store.Count()
	log.Printf("Worker Stats - Keys: %d", keyCount)
}

func (w *Worker) Stop() {
	close(w.stopChan)
	<-w.done
	log.Println("Background worker stopped")
}

package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	mu sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	// defer wg.Done()
	defer func(){
		wg.Done()
		p.mu.Unlock()
	}()
	p.mu.Lock()
	p.views += 1
	// p.mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	myPost := post{views: 0}

	for range 1000{
		wg.Add(1)
		go myPost.inc(&wg)
	}

	wg.Wait()
	fmt.Println(myPost.views)
}
package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	start := time.Now()
	fmt.Println("start", time.Since(start))
	inputData := []int{0, 1, 1, 2, 3, 5, 8}
	// inputData := []int{0, 1}
	ExecutePipeline(func(in, out chan interface{}) {
		for _, fibNum := range inputData {
			out <- fibNum
		}
	}, SingleHash, MultiHash, CombineResults, func(in, out chan interface{}) {
		for rawData := range in {
			data := fmt.Sprintf("%v", rawData)
			fmt.Println("end", time.Since(start))
			fmt.Println("RESULT: ", data)
		}
	})
	fmt.Println("end")
}

func ExecutePipeline(jobs ...job) {
	channelCount := len(jobs) - 1
	chanSlice := make([]chan interface{}, channelCount, 100)
	chanDone := make(chan interface{})
	for i := 0; i < channelCount; i++ {
		chanSlice[i] = make(chan interface{})
	}
	fmt.Println(len(chanSlice))
	for j := 0; j < len(jobs); j++ {
		if j == 0 {
			go jobCloser(jobs[j], nil, chanSlice[j])
		} else if j == len(jobs)-1 {
			go jobCloser(jobs[j], chanSlice[j-1], chanDone)
		} else {
			go jobCloser(jobs[j], chanSlice[j-1], chanSlice[j])
		}
	}
	<-chanDone
}

func SingleHash(in, out chan interface{}) {
	wg := new(sync.WaitGroup)
	for rawData := range in {
		data := fmt.Sprintf("%v", rawData)
		crc32Chan := make(chan string)
		wg.Add(1)
		go func() {
			defer close(crc32Chan)
			crc32Chan <- DataSignerCrc32(data)
		}()
		curMd5 := DataSignerMd5(data)
		go func() {
			defer wg.Done()
			crc32ValueMd5 := DataSignerCrc32(curMd5)
			crc32Value := <-crc32Chan
			result := crc32Value + "~" + crc32ValueMd5
			out <- result
		}()
	}
	wg.Wait()
}

func MultiHash(in, out chan interface{}) {
	outerWg := new(sync.WaitGroup)
	for rawData := range in {
		outerWg.Add(1)
		go func(raw interface{}, outerWg *sync.WaitGroup) {
			defer outerWg.Done()
			innerWg := new(sync.WaitGroup)
			data := fmt.Sprintf("%v", raw)
			hashArray := [6]string{}
			for i := 0; i < len(hashArray); i++ {
				innerWg.Add(1)
				go func(num int, wg *sync.WaitGroup) {
					defer wg.Done()
					hashArray[num] = DataSignerCrc32(strconv.Itoa(num) + data)
				}(i, innerWg)
			}
			innerWg.Wait()
			out <- strings.Join(hashArray[:], "")
		}(rawData, outerWg)
	}
	outerWg.Wait()
}

func CombineResults(in, out chan interface{}) {
	strSlice := make([]string, 0, 8)
	for rawData := range in {
		data := fmt.Sprintf("%v", rawData)
		strSlice = append(strSlice, data)
	}
	sort.Slice(strSlice, func(i, j int) bool { return strSlice[i] < strSlice[j] })
	result := strings.Join(strSlice, "_")
	out <- result
}

func jobCloser(job job, in, out chan interface{}) {
	defer close(out)
	job(in, out)
}

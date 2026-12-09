package homework

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// 指针
func Plus10(v *int) {
	*v += 10
}

func ArraysInt(arr *[]int) {
	for _, v := range *arr {
		v *= 2
	}
}

// Goroutine
func goroutineDemo1() {

	// 打印奇数
	go func() {
		for i := 1; i <= 10; i++ {
			if i%2 != 0 {
				fmt.Println("奇数：%d", i)
			}
		}
	}()

	// 打印偶数
	go func() {
		for i := 2; i <= 10; i++ {
			if i%2 == 0 {
				fmt.Println("奇数：%d", i)
			}
		}
	}()

	// demo2
	worker := 10
	var wg sync.WaitGroup
	for i := 1; i <= worker; i++ {
		wg.Add(1)
		go func(worker int) {
			goroutineDemo2(&wg, worker)
		}(i)
	}
	wg.Wait()

}

func goroutineDemo2(wg *sync.WaitGroup, worker int) {
	defer wg.Done()
	now := time.Now()
	for i := 0; i < 500; i++ {
		fmt.Print("干活中")
	}
	elapsed := time.Since(now)
	fmt.Printf("干活完成当前goroutine: 【%d】, 执行耗时花费【%d】\n", worker, elapsed.Milliseconds())
}

// 面向对象 demo1
type Shape interface {
	Area()
	Perimeter()
}

type Rectangle struct {
}

func (r *Rectangle) Area() {

}

func (r *Rectangle) Perimeter() {

}

type Circle struct {
}

func (r *Circle) Area() {

}

func (r *Circle) Perimeter() {}

// demo2
type Person struct {
	Name string
	Age  int
}

type Employee struct {
	EmployeeID int
	Person
}

func PrintInfo(e Employee) {
	fmt.Printf("姓名：%v、年龄：%d", e.Name, e.Age)
}

// channel demo1

func ChannelDemo1() {
	c := make(chan int, 100)

	var wg sync.WaitGroup
	wg.Add(2)
	//生产
	go func() {
		defer func() {
			close(c)
			wg.Done()
		}()

		for i := 1; i <= 100; i++ {
			c <- i
		}
	}()

	go func() {
		defer wg.Done()

		for v := range c {
			fmt.Println(v)
		}

		fmt.Println("程序执行结束")

	}()

	wg.Wait()

}

// sync.mutex
func MutexDemo1() {

	var wg sync.WaitGroup
	var lock sync.Mutex
	count := 0
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				lock.Lock()
				count++

				lock.Unlock()
			}
		}()
	}
	wg.Wait()

	fmt.Printf("数据是否安全：%d \n", count)
}

func MutexDemo2() {

	var wg sync.WaitGroup
	var count atomic.Int64
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				count.Add(1)
			}
		}()
	}
	wg.Wait()

	fmt.Printf("数据是否安全：%d \n", count.Load())
}

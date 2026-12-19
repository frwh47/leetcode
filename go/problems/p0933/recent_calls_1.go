package p0933

type RecentCounter struct {
	data []int
}

func Constructor() RecentCounter {
	data := make([]int, 0, 100)
	return RecentCounter{data: data}
}

func (this *RecentCounter) Ping(t int) int {
	this.data = append(this.data, t)
	n := len(this.data)
	i := 0
	for ; i < n; i++ {
		if this.data[i] >= t-3000 {
			break
		}
	}
	this.data = this.data[i:]
	return len(this.data)
}

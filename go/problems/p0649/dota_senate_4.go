package p0649

type Solution4 struct{}

type DoublyLinkedListNode struct {
	senator byte
	next    *DoublyLinkedListNode
	prev    *DoublyLinkedListNode
}

func newLinkedList() *DoublyLinkedListNode {
	dummy := &DoublyLinkedListNode{}
	dummy.next = dummy
	dummy.prev = dummy
	return dummy
}

func (this *DoublyLinkedListNode) remove(node *DoublyLinkedListNode) {
	if node == nil || node.next == nil || node.prev == nil {
		return
	}
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (this *DoublyLinkedListNode) pushBack(node *DoublyLinkedListNode) {
	if node == nil || node == this {
		return
	}
	this.remove(node)

	node.next = this
	node.prev = this.prev
	this.prev.next = node
	this.prev = node
}

// 自己实现双链表 模拟投票
// 时间复杂度 O(N*N)
// 空间复杂度 O(N)
func (so *Solution4) predictPartyVictory(senate string) string {
	dummy := newLinkedList()
	n := len(senate)
	rCount, dCount := 0, 0
	for i := 0; i < n; i++ {
		if senate[i] == 'R' {
			rCount++
		} else {
			dCount++
		}
		node := &DoublyLinkedListNode{senator: senate[i]}
		dummy.pushBack(node)
	}

	for rCount > 0 && dCount > 0 {
		cur := dummy.next
		for p := cur.next; p != dummy; {
			if p.senator == cur.senator {
				p = p.next
			} else {
				if p.senator == 'R' {
					rCount--
				} else {
					dCount--
				}
				// 禁止对手，删除
				dummy.remove(p)

				// 把cur从首端移到末端
				// 从首端摘下
				dummy.remove(cur)

				// 加到末端
				dummy.pushBack(cur)
				break
			}
		}
	}

	if rCount > 0 {
		return "Radiant"
	}
	if dCount > 0 {
		return "Dire"
	}
	return ""
}

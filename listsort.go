package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}

	slow := l
	fast := l
	var prev *NodeI

	for fast != nil && fast.Next != nil {
		prev = slow
		slow = slow.Next
		fast = fast.Next.Next
	}

	prev.Next = nil

	left := ListSort(l)
	right := ListSort(slow)

	return merge(left, right)
}

func merge(left, right *NodeI) *NodeI {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}

	if left.Data <= right.Data {
		left.Next = merge(left.Next, right)
		return left
	}
	right.Next = merge(left, right.Next)
	return right
}

package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	// Step 1: handle empty
	if n1 == nil {
		return n2
	}
	if n2 == nil {
		return n1
	}

	var head *NodeI

	// Step 2: pick starting node
	if n1.Data < n2.Data {
		head = n1
		n1 = n1.Next
	} else {
		head = n2
		n2 = n2.Next
	}

	current := head

	// Step 3: merge
	for n1 != nil && n2 != nil {
		if n1.Data < n2.Data {
			current.Next = n1
			n1 = n1.Next
		} else {
			current.Next = n2
			n2 = n2.Next
		}
		current = current.Next
	}

	// Step 4: attach remaining
	if n1 != nil {
		current.Next = n1
	} else {
		current.Next = n2
	}

	return head
}

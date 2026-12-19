package v2

import . "LeetCode-Go/collections"

func mergeKLists(lists []*ListNode) *ListNode {
	n := len(lists)
	if n == 0 {
		return nil
	}
	for interval := 1; interval < n; interval *= 2 {
		for i := 0; i+interval < n; i += interval * 2 {
			lists[i] = merge(lists[i], lists[i+interval])
		}
	}
	return lists[0]
}

func merge(x, y *ListNode) *ListNode {
	dummy := &ListNode{}
	node := dummy
	for x != nil && y != nil {
		if x.Val <= y.Val {
			node.Next = x
			x = x.Next
		} else {
			node.Next = y
			y = y.Next
		}
		node = node.Next
	}
	if x != nil {
		node.Next = x
	} else {
		node.Next = y
	}
	return dummy.Next
}

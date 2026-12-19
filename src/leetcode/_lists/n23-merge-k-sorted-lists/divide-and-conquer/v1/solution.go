package v1

import . "LeetCode-Go/collections"

func mergeKLists(lists []*ListNode) *ListNode {
	n := len(lists)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return lists[0]
	}
	return merge(mergeKLists(lists[:n/2]), mergeKLists(lists[n/2:]))
}

func merge(x, y *ListNode) *ListNode {
	if x == nil {
		return y
	}
	if y == nil {
		return x
	}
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

/**
Run time O(n)
Space O(1)
 */

func hasCycle(head *ListNode) bool {
	if head == nil {
		return false
	}
	s := head
	f := head

	for f.Next != nil && f.Next.Next != nil {
		s = s.Next
		f = f.Next.Next
		if s.Val == f.Val {
			return true
		}
	}
	return false
}

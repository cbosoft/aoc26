package main

import "slices"

type Set map[int]bool;

func newSet() Set {
	return make(Set)
}

func newSetFromValues(v ...int) Set {
	rv := newSet()
	for _, vi := range v {
		rv.add(vi)
	}
	return rv
}

func (s *Set) asSlice() []int {
	rv := make([]int, len(*s))

	i := 0
	for k := range *s {
		rv[i] = k
		i++
	}
	slices.Sort(rv)
	return rv
}

func (s *Set) eq(other Set) bool {
	a := s.asSlice()
	b := other.asSlice()
	return slices.Equal(a, b)
}

func (s Set) add(i int) {
	s[i] = true
}

func (s Set) remove(i int) {
	delete(s, i)
}

func (s Set) contains(i int) bool {
	return s[i]
}

func (s Set)union(other Set) Set {
	result := newSet()
	for k := range s {
		result.add(k)
	}
	for k := range other {
		result.add(k)
	}
	return result
}

func (s Set)intersection(other ...Set) Set {
	result := newSet()
	for k := range s {
		ok := true
		for _, o := range other {
			if !o.contains(k) {
				ok = false
				break
			}
		}
		if ok {
			result.add(k)
		}
	}
	return result
}

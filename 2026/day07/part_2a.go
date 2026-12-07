func resolve_point(point string, rel map[string][]string, pend *map[string]struct{}) (int, int) {
	// resolve the point given the relations
	p_rel := rel[point] // the relations

	for _, r := range p_rel {
		// first look for equals, that's easy
		split := strings.Split(r, "->")
		if split[0] == "EQUAL" {
			xys := strings.Split(split[1], ",")
			x, _ := strconv.Atoi(xys[0])
			y, _ := strconv.Atoi(xys[1])
			delete((*pend), point) // point is no longer pending
			return x, y
		}
	}

	for _, r := range p_rel {
		// congruents is also easy if the congruent point is resolved
		split := strings.Split(r, "->")
		if split[0] == "CONGRUENT" {
			q := split[1]

			_, qpend := (*pend)[q]

			if qpend {
				continue // one of the values we need is pending
			}

			qx, qy := resolve_point(q, rel, pend)

			if qx == -1 || qy == -1 { // couldn't resolve, mark pending
				(*pend)[q] = struct{}{}
				continue
			}

			return qx, qy
		}
	}

	for _, r := range p_rel {
		// try FROM now
		split := strings.Split(r, "->")
		if split[0] == "FROM" {
			qxy := strings.Split(split[1], ",")
			q, oxs, oys := qxy[0], qxy[1], qxy[2]

			_, qpend := (*pend)[q]

			if qpend {
				continue // one of the values we need is pending
			}

			ox, _ := strconv.Atoi(oxs)
			oy, _ := strconv.Atoi(oys)
			qx, qy := resolve_point(q, rel, pend)

			if qx == -1 || qy == -1 { // couldn't resolve, mark pending
				(*pend)[q] = struct{}{}
				continue
			}

			return qx + ox, qy + oy
		}
	}

	for _, r := range p_rel {
		// next check betweens
		split := strings.Split(r, "->")
		if split[0] == "BETWEEN" {
			ab := strings.Split(split[1], ",")

			_, apend := (*pend)[ab[0]]
			_, bpend := (*pend)[ab[1]]

			if apend || bpend {
				continue // one of the values we need is pending
			}

			ax, ay := resolve_point(ab[0], rel, pend) // might not work
			bx, by := resolve_point(ab[1], rel, pend)

			if ax == -1 || ay == -1 { // couldn't resolve, mark pending
				(*pend)[ab[0]] = struct{}{}
			}

			if bx == -1 || by == -1 { // couldn't resolve, mark pending
				(*pend)[ab[1]] = struct{}{}
			}

			if ax != -1 && ay != -1 && bx != -1 && by != -1 {
				return (ax + bx) / 2, (ay + by) / 2
			}
		}
	}

	for _, r := range p_rel {
		// next check extends
		split := strings.Split(r, "->")
		if split[0] == "EXTENDS" {
			ab := strings.Split(split[1], ",")

			_, apend := (*pend)[ab[0]]
			_, bpend := (*pend)[ab[1]]

			if apend || bpend {
				continue // one of the values we need is pending
			}

			ax, ay := resolve_point(ab[0], rel, pend) // might not work
			bx, by := resolve_point(ab[1], rel, pend)

			if ax == -1 || ay == -1 { // couldn't resolve, mark pending
				(*pend)[ab[0]] = struct{}{}
			}

			if bx == -1 || by == -1 { // couldn't resolve, mark pending
				(*pend)[ab[1]] = struct{}{}
			}

			if ax != -1 && ay != -1 && bx != -1 && by != -1 {
				return 2*bx - ax, 2*by - ay
			}
		}
	}

	return -1, -1
}

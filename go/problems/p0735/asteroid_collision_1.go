package p0735

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) asteroidCollision(asteroids []int) []int {
	stack := make([]int, 0, len(asteroids))
	for _, ast := range asteroids {
		if ast > 0 {
			// 遇到向右飞行的小行星 入栈
			stack = append(stack, ast)
		} else if ast < 0 {
			// 遇到向左飞行的小行星 需要根据栈顶的行星 判断是否碰撞，以及碰撞结果
			if len(stack) == 0 {
				// 栈空 不会碰撞 入栈
				stack = append(stack, ast)
			} else {
				// 先假定 这颗小行星 能存活
				alive := true
				for len(stack) > 0 {
					sn := len(stack)
					top := stack[sn-1]
					if top < 0 {
						// 栈顶小行星 也是向左飞行 不会碰撞
						break
					}
					// 栈顶小行星 向右飞行，会碰撞，根据质量大小判断碰撞结果
					if top > -ast {
						// 栈顶小行星质量更大， 此小行星湮灭
						alive = false
						break
					} else if top == -ast {
						// 两颗小行星质量相等，都湮灭
						stack = stack[:sn-1]
						alive = false
						break
					} else {
						// 栈顶小行星 质量小，湮灭，此小行星继续存活，继续和下一个栈顶小行星比较
						stack = stack[:sn-1]
						alive = true
					}
				}
				if alive {
					stack = append(stack, ast)
				}
			}
		}
	}
	return stack
}

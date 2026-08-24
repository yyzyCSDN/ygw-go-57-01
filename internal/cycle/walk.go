package cycle

// Walk 沿引用链展开，返回以 root 为起点的全部可达节点。
func Walk(g Graph, root string) ([]string, error) {
	seen := make(map[string]bool)
	var out []string
	var walk func(name string) error
	walk = func(name string) error {
		if seen[name] {
			return nil
		}
		seen[name] = true
		out = append(out, name)
		refs, err := g.RefsOf(name)
		if err != nil {
			return err
		}
		for _, target := range refs {
			if err := walk(target.Name); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, err
	}
	return out, nil
}

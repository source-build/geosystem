export function listToTreeOptimized(list: any[]) {
  const map = list.reduce((acc, item) => {
    const node = { ...item, children: [] };
    acc.set(item.id, node);
    return acc;
  }, new Map());

  const buildTree = (nodeId: number) => {
    const node = map.get(nodeId);
    if (!node) return;

    const children = Array.from(map.values()).filter(
      (item: any) => item.parent_id === nodeId,
    );

    children.forEach((child: any) => {
      node.children.push(buildTree(child.id));
    });

    return node;
  };

  const roots: any[] = [];
  map.forEach((node: any) => {
    if (node.parent_id == null || !map.has(node.parent_id)) {
      roots.push(buildTree(node.id));
    }
  });

  return roots;
}

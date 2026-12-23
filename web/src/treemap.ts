export type Rect = { x: number; y: number; w: number; h: number }

// treemap splits a box into one rectangle per weight, area proportional to weight.
// Weights must be positive and sorted largest first; the result keeps their order.
export function treemap(weights: number[], { x, y, w, h }: Rect): Rect[] {
  if (weights.length < 2) return weights.map(() => ({ x, y, w, h }))
  const total = weights.reduce((a, b) => a + b, 0)
  // Cut where the two halves weigh closest to the same.
  let cut = 1
  let head = weights[0]
  while (cut < weights.length - 1 && Math.abs(total - 2 * (head + weights[cut])) < Math.abs(total - 2 * head)) head += weights[cut++]
  const share = head / total
  const [a, b] =
    w >= h
      ? [{ x, y, w: w * share, h }, { x: x + w * share, y, w: w * (1 - share), h }]
      : [{ x, y, w, h: h * share }, { x, y: y + h * share, w, h: h * (1 - share) }]
  return [...treemap(weights.slice(0, cut), a), ...treemap(weights.slice(cut), b)]
}

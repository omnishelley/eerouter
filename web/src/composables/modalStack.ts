// Tracks open AppModal instances so stacked dialogs only react to Escape at the topmost layer.
const stack: symbol[] = []

export function pushModal(id: symbol) {
  const idx = stack.indexOf(id)
  if (idx >= 0) stack.splice(idx, 1)
  stack.push(id)
}

export function removeModal(id: symbol) {
  const idx = stack.indexOf(id)
  if (idx >= 0) stack.splice(idx, 1)
}

export function isTopModal(id: symbol) {
  return stack.length > 0 && stack[stack.length - 1] === id
}

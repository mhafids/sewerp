/**
 * Reads a list item and throws when the index is out of range. Seed data and
 * test fixtures rely on fixed indices, so a missing entry is a bug rather than
 * a runtime condition to paper over.
 */
export function at<T>(list: readonly T[], index: number): T {
  const item = list[index];
  if (item === undefined) {
    throw new Error(`Missing item at index ${index}`);
  }
  return item;
}

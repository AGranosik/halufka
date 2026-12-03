/** A route id of the path, or null when it is not a positive whole number that survives the round trip. */
export function parsePositiveId(value: string | undefined): number | null {
  if (value === undefined || !/^[1-9]\d*$/.test(value)) return null;
  const id = Number(value);
  return Number.isSafeInteger(id) ? id : null;
}

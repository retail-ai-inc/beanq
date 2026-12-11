// Payloads may contain JSON or plain text. Formatting is for display only.
export function formatPayload(value, indent = 2) {
  if (value === null || value === undefined) {
    return "";
  }
  if (typeof value !== "string") {
    return JSON.stringify(value, null, indent);
  }
  try {
    return JSON.stringify(JSON.parse(value), null, indent);
  } catch (_) {
    return value;
  }
}

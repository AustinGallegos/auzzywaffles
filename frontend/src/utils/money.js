export function formatDollars(amount) {
  const absAmount = Math.abs(amount);
  const formatted = absAmount.toLocaleString("en-US");
  return amount < 0 ? `-🧇${formatted}` : `🧇${formatted}`;
}

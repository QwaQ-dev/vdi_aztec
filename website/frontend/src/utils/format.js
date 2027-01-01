export function truncateMiddle(str, start = 10, end = 6) {
  if (!str) return '- ';
  if (str.length <= start + end + 3) return str;
  return `${str.slice(0, start)}…${str.slice(-end)}`;
}

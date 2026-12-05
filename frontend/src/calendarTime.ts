import type { Slot } from './api/generated'

export function createCalendarFormatters(timeZone: string) {
  const timeFormat = new Intl.DateTimeFormat('ru-RU', {
    timeZone,
    hour: '2-digit',
    minute: '2-digit',
  })
  const dateFormat = new Intl.DateTimeFormat('ru-RU', {
    timeZone,
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })

  const formatTime = timeFormat.format

  function formatInterval({ startAt, endAt }: Slot) {
    return `${dateFormat.format(startAt)}, ${formatTime(startAt)}–${formatTime(endAt)} (МСК)`
  }

  return { formatTime, formatInterval }
}

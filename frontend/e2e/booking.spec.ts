import { expect, test } from '@playwright/test'

test.use({ timezoneId: 'America/Los_Angeles' })

test('an owner can create a type and see the guest booking and contact details', async ({
  context,
  page: owner,
  request,
}) => {
  await owner.goto('/admin/event-types/new')
  await owner.getByLabel('Идентификатор').fill('intro-call')
  await owner.getByLabel('Название').fill('Встреча для знакомства')
  await owner.getByLabel('Описание').fill('Обсудим цели и следующие шаги.')
  await owner.getByLabel('Длительность, минуты').fill('45')
  await owner.getByRole('button', { name: 'Сохранить тип встречи' }).click()
  await expect(owner.getByRole('status')).toHaveText('Тип встречи «Встреча для знакомства» создан.')

  const availability = await request.get('/api/event-types/intro-call/slots')
  expect(availability.ok()).toBe(true)
  const { days }: { days: { date: string; slots: unknown[] }[] } = await availability.json()
  // Use the middle of the window so the date stays bookable across Moscow midnight.
  const freeDay = days.slice(4, 11).find((day) => day.slots.length > 0)
  if (!freeDay) throw new Error('Expected a working day with a free slot')
  const { shortDate, longDate } = formatCalendarDate(freeDay.date)

  const guest = await context.newPage()
  await guest.goto('/')
  await guest.getByRole('link', { name: 'Записаться на звонок' }).click()
  await guest.getByRole('link', { name: /Встреча для знакомства/ }).click()
  await guest.getByRole('button', { name: shortDate, exact: true }).click()
  await guest.getByRole('button', { name: '13:15', exact: true }).click()
  await guest.getByLabel('Имя').fill('Вера Тестова')
  const guestEmail = '"vera test"@example.com'
  await guest.getByLabel('Email').fill(guestEmail)
  await guest.getByRole('button', { name: 'Подтвердить запись' }).click()
  const interval = `${longDate}, 13:15–14:00 (МСК)`
  await expect(guest.getByRole('status')).toContainText('Запись подтверждена')
  await expect(guest.getByRole('status')).toContainText('Встреча для знакомства')
  await expect(guest.getByRole('status')).toContainText(interval)

  await owner.getByRole('link', { name: 'Предстоящие встречи' }).click()
  await expect(owner).toHaveURL('/admin/bookings')
  const meeting = owner.getByRole('listitem').filter({ hasText: 'Встреча для знакомства' })
  await expect(meeting).toContainText(interval)
  await expect(meeting).toContainText('Вера Тестова')
  await expect(meeting).toContainText(guestEmail)
})

test('a guest can choose a new slot after another guest books the same time', async ({
  baseURL,
  browser,
  page: firstGuest,
  request,
}) => {
  const availability = await request.get('/api/event-types/consultation/slots')
  expect(availability.ok()).toBe(true)
  const { days }: { days: { date: string; slots: unknown[] }[] } = await availability.json()
  // Skip the first day so a Moscow midnight during the test won't close the booking window on it.
  const freeDay = days.slice(1).find((day) => day.slots.length > 0)
  if (!freeDay) throw new Error('Expected a working day with a free slot')
  const { shortDate, longDate } = formatCalendarDate(freeDay.date)

  const secondSession = await browser.newContext({ baseURL, timezoneId: 'America/Los_Angeles' })
  try {
    const secondGuest = await secondSession.newPage()
    for (const guest of [firstGuest, secondGuest]) {
      await guest.goto('/booking/consultation')
      await guest.getByRole('button', { name: shortDate, exact: true }).click()
      await guest.getByRole('button', { name: '09:00', exact: true }).click()
      await expect(guest.getByLabel('Имя')).toBeVisible()
    }

    await firstGuest.getByLabel('Имя').fill('Анна')
    await firstGuest.getByLabel('Email').fill('anna@example.com')
    await secondGuest.getByLabel('Имя').fill('Борис')
    await secondGuest.getByLabel('Email').fill('boris@example.com')

    await firstGuest.getByRole('button', { name: 'Подтвердить запись' }).click()
    await expect(firstGuest.getByRole('status')).toContainText('Запись подтверждена')
    await expect(firstGuest.getByRole('status')).toContainText('Консультация')
    await expect(firstGuest.getByRole('status')).toContainText(`${longDate}, 09:00–09:30 (МСК)`)

    await secondGuest.getByRole('button', { name: 'Подтвердить запись' }).click()
    await expect(secondGuest.getByRole('alert')).toHaveText(
      'Это время уже занято. Выберите другой слот',
    )
    await expect(secondGuest.getByRole('button', { name: '09:00', exact: true })).toHaveCount(0)
    await expect(secondGuest.getByLabel('Имя')).toHaveValue('Борис')
    await expect(secondGuest.getByLabel('Email')).toHaveValue('boris@example.com')

    await secondGuest.getByRole('button', { name: '09:30', exact: true }).click()
    await secondGuest.getByRole('button', { name: 'Подтвердить запись' }).click()
    await expect(secondGuest.getByRole('status')).toContainText(`${longDate}, 09:30–10:00 (МСК)`)
  } finally {
    await secondSession.close()
  }
})

function formatCalendarDate(calendarDate: string) {
  const date = new Date(`${calendarDate}T00:00:00Z`)
  const shortDate = new Intl.DateTimeFormat('ru-RU', {
    timeZone: 'UTC',
    weekday: 'short',
    day: 'numeric',
    month: 'short',
  }).format(date)
  const longDate = new Intl.DateTimeFormat('ru-RU', {
    timeZone: 'UTC',
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(date)
  return { shortDate, longDate }
}

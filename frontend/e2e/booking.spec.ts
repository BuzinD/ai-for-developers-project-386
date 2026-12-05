import { expect, test } from '@playwright/test'

test.use({ timezoneId: 'America/Los_Angeles' })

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
  const date = new Date(`${freeDay.date}T00:00:00Z`)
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

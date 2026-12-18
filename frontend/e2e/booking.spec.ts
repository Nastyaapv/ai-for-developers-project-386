import { expect, test, type APIRequestContext } from '@playwright/test';

type EventType = {
  id: string;
  title: string;
};

type Slot = {
  start: string;
  end: string;
};

async function getFirstSlot(request: APIRequestContext, title: string): Promise<Slot> {
  const typesResponse = await request.get('/api/event-types');
  expect(typesResponse.ok()).toBeTruthy();
  const types = (await typesResponse.json()) as EventType[];
  const eventType = types.find((item) => item.title === title);
  expect(eventType, `тип встречи «${title}» должен быть в публичном списке`).toBeTruthy();

  const slotsResponse = await request.get(`/api/event-types/${eventType!.id}/slots`);
  expect(slotsResponse.ok()).toBeTruthy();
  const slots = (await slotsResponse.json()) as Slot[];
  expect(slots.length, 'должен быть хотя бы один свободный слот').toBeGreaterThan(0);
  const slot = slots[0];
  expect(slot).toBeTruthy();
  return slot;
}

test('владелец создаёт тип встречи, гость бронирует слот, владелец видит встречу', async ({
  page,
  request,
}) => {
  const unique = Date.now();
  const title = `E2E встреча ${unique}`;
  const email = `e2e-${unique}@example.com`;

  await page.goto('/admin');
  await expect(page.getByRole('heading', { name: 'Календарь владельца' })).toBeVisible();

  await page.getByRole('button', { name: 'Создать тип встречи' }).click();
  await page.getByLabel(/Название/).fill(title);
  await page.getByLabel(/Описание/).fill('Сценарий бронирования из Playwright');
  await page.getByLabel(/Длительность, минут/).fill('30');
  await page.getByRole('button', { name: 'Сохранить' }).click();
  await expect(page.getByRole('cell', { name: title })).toBeVisible();

  const slot = await getFirstSlot(request, title);
  const [datePart, timePart] = slot.start.split('T');
  const [year, month, day] = datePart.split('-');
  const dateLabel = `${day}.${month}.${year}`;
  const startTime = timePart.slice(0, 5);

  await page.goto('/booking');
  await expect(page.getByRole('heading', { name: 'Бронирование' })).toBeVisible();
  await page.getByRole('button', { name: `Выбрать тип «${title}»` }).click();
  await page.getByRole('button', { name: dateLabel }).click();
  await page.getByRole('button', { name: `Слот ${startTime}` }).click();

  await page.getByLabel(/Имя/).fill('Гость E2E');
  await page.getByLabel(/Email/).fill(email);
  await page.getByLabel(/Комментарий/).fill('Комментарий E2E');
  await page.getByRole('button', { name: 'Забронировать' }).click();

  const confirmation = page.getByTestId('booking-confirmation');
  await expect(confirmation).toBeVisible();
  await expect(confirmation).toContainText('Вы забронировали звонок');
  await expect(confirmation).toContainText(title);
  await expect(confirmation).toContainText(startTime);

  await page.goto('/admin');
  await page.getByRole('tab', { name: 'Встречи' }).click();
  await expect(page.getByText('Гость E2E')).toBeVisible();
  await expect(page.getByText(email)).toBeVisible();
  await expect(page.getByText('Комментарий E2E')).toBeVisible();
  await expect(page.getByRole('cell', { name: title })).toBeVisible();
});

import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import dayjs from 'dayjs';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { listEventTypeSlots, listEventTypes, type EventType } from '../client';
import { BookingPage } from './BookingPage';

vi.mock('../client', () => ({
  listEventTypes: vi.fn(),
  listEventTypeSlots: vi.fn(),
  createBooking: vi.fn(),
  getBooking: vi.fn(),
}));

const eventTypes: EventType[] = [
  {
    id: 'type-1',
    title: 'Знакомство',
    description: 'Короткий звонок',
    durationMinutes: 15,
    archived: false,
  },
  {
    id: 'type-2',
    title: 'Консультация',
    description: 'Ответы на вопросы',
    durationMinutes: 30,
    archived: false,
  },
];

const today = dayjs().format('YYYY-MM-DD');
const tomorrow = dayjs().add(1, 'day').format('YYYY-MM-DD');

beforeEach(() => {
  vi.mocked(listEventTypes).mockResolvedValue({
    data: eventTypes,
    error: undefined,
    response: new Response(),
  } as never);
  vi.mocked(listEventTypeSlots).mockResolvedValue({
    data: [
      {
        start: `${today}T10:00:00+03:00`,
        end: `${today}T10:15:00+03:00`,
      },
      {
        start: `${today}T10:15:00+03:00`,
        end: `${today}T10:30:00+03:00`,
      },
      {
        start: `${tomorrow}T11:00:00+03:00`,
        end: `${tomorrow}T11:15:00+03:00`,
      },
    ],
    error: undefined,
    response: new Response(),
  } as never);
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function renderPage() {
  return render(
    <MantineProvider>
      <MemoryRouter>
        <BookingPage />
      </MemoryRouter>
    </MantineProvider>,
  );
}

describe('страница бронирования: слоты', () => {
  it('загружает слоты после выбора типа и показывает слоты выбранного дня', async () => {
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Выбрать тип «Знакомство»' }));

    expect(await screen.findByText('Выберите день в календаре')).toBeInTheDocument();
    expect(listEventTypeSlots).toHaveBeenCalledWith({ path: { id: 'type-1' } });

    fireEvent.click(screen.getByRole('button', { name: dayjs(today).format('DD.MM.YYYY') }));

    expect(await screen.findByRole('button', { name: 'Слот 10:00' })).toHaveTextContent(
      '10:00–10:15',
    );
    expect(screen.getByRole('button', { name: 'Слот 10:15' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Слот 11:00' })).not.toBeInTheDocument();
  });

  it('делает недоступными дни без свободных слотов', async () => {
    renderPage();
    await screen.findByText('Знакомство');
    fireEvent.click(screen.getByRole('button', { name: 'Выбрать тип «Знакомство»' }));
    await screen.findByText('Выберите день в календаре');

    const unavailableDay = dayjs(today).add(2, 'day').format('DD.MM.YYYY');
    expect(screen.getByRole('button', { name: unavailableDay })).toBeDisabled();
  });

  it('показывает пустое состояние, если свободных слотов нет', async () => {
    vi.mocked(listEventTypeSlots).mockResolvedValue({
      data: [],
      error: undefined,
      response: new Response(),
    } as never);
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Выбрать тип «Знакомство»' }));

    expect(await screen.findByText('Нет свободных слотов')).toBeInTheDocument();
  });

  it('показывает ошибку загрузки слотов и повторяет запрос', async () => {
    vi.mocked(listEventTypeSlots)
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce({
        data: [{ start: `${today}T10:00:00+03:00`, end: `${today}T10:15:00+03:00` }],
        error: undefined,
        response: new Response(),
      } as never);
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Выбрать тип «Знакомство»' }));
    expect(await screen.findByText('Не удалось загрузить слоты')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }));
    expect(await screen.findByText('Выберите день в календаре')).toBeInTheDocument();
  });
});

import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import dayjs from 'dayjs';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  createBooking,
  getBooking,
  listEventTypeSlots,
  listEventTypes,
  type Booking,
  type EventType,
} from '../client';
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

const booking: Booking = {
  id: 'booking-1',
  eventTypeId: 'type-1',
  start: `${today}T10:00:00+03:00`,
  end: `${today}T10:15:00+03:00`,
  guestName: 'Иван',
  guestEmail: 'ivan@example.com',
  guestComment: 'Вопрос',
  createdAt: `${today}T08:00:00+03:00`,
};

async function openBookingForm() {
  renderPage();
  await screen.findByText('Знакомство');
  fireEvent.click(screen.getByRole('button', { name: 'Выбрать тип «Знакомство»' }));
  await screen.findByText('Выберите день в календаре');
  fireEvent.click(screen.getByRole('button', { name: dayjs(today).format('DD.MM.YYYY') }));
  fireEvent.click(await screen.findByRole('button', { name: 'Слот 10:00' }));
  fireEvent.change(await screen.findByLabelText(/Имя/), { target: { value: 'Иван' } });
  fireEvent.change(screen.getByLabelText(/Email/), { target: { value: 'ivan@example.com' } });
  fireEvent.change(screen.getByLabelText(/Комментарий/), { target: { value: 'Вопрос' } });
}

describe('страница бронирования: форма и ошибки', () => {
  beforeEach(() => {
    vi.mocked(createBooking).mockResolvedValue({
      data: booking,
      error: undefined,
      response: new Response(),
    } as never);
    vi.mocked(getBooking).mockResolvedValue({
      data: booking,
      error: undefined,
      response: new Response(),
    } as never);
  });

  it('создаёт бронь через SDK и показывает подтверждение', async () => {
    await openBookingForm();
    fireEvent.click(screen.getByRole('button', { name: 'Забронировать' }));

    await waitFor(() => {
      expect(createBooking).toHaveBeenCalledWith({
        body: {
          eventTypeId: 'type-1',
          start: `${today}T10:00:00+03:00`,
          guestName: 'Иван',
          guestEmail: 'ivan@example.com',
          guestComment: 'Вопрос',
        },
      });
    });
    await waitFor(() => {
      expect(getBooking).toHaveBeenCalledWith({ path: { id: 'booking-1' } });
    });
    expect(await screen.findByText('Вы забронировали звонок')).toBeInTheDocument();
    const confirmationCard = screen.getByTestId('booking-confirmation');
    expect(within(confirmationCard).getByText('Знакомство')).toBeInTheDocument();
    expect(
      within(confirmationCard).getByText(
        `Время: ${dayjs(today).format('DD.MM.YYYY')} 10:00–10:15 (МСК)`,
      ),
    ).toBeInTheDocument();
  });

  it('показывает конфликт слота и обновляет слоты', async () => {
    vi.mocked(createBooking).mockResolvedValue({
      error: {
        type: 'slot_taken',
        title: 'Слот занят',
        status: 409,
        detail: 'Это время уже занято. Выберите другой слот.',
      },
      response: new Response(),
    } as never);
    await openBookingForm();
    fireEvent.click(screen.getByRole('button', { name: 'Забронировать' }));

    expect(
      await screen.findByText('Это время уже занято. Выберите другой слот.'),
    ).toBeInTheDocument();
    await waitFor(() => {
      expect(listEventTypeSlots).toHaveBeenCalledTimes(2);
    });
    expect(screen.queryByRole('button', { name: 'Забронировать' })).not.toBeInTheDocument();
  });

  it('показывает существующую бронь для email', async () => {
    vi.mocked(createBooking).mockResolvedValue({
      error: {
        type: 'email_has_booking',
        title: 'Уже есть будущая запись',
        status: 409,
        detail: 'На этот email уже есть будущая бронь.',
        existingBooking: {
          start: `${tomorrow}T11:00:00+03:00`,
          end: `${tomorrow}T11:15:00+03:00`,
        },
      },
      response: new Response(),
    } as never);
    await openBookingForm();
    fireEvent.click(screen.getByRole('button', { name: 'Забронировать' }));

    expect(await screen.findByText('На этот email уже есть будущая бронь.')).toBeInTheDocument();
    expect(screen.getByText(/Существующая запись:/).textContent?.replace(/\s+/g, ' ')).toContain(
      `${dayjs(tomorrow).format('DD.MM.YYYY')} 11:00–11:15 (МСК)`,
    );
  });

  it('показывает ошибки валидации полей', async () => {
    vi.mocked(createBooking).mockResolvedValue({
      error: {
        type: 'validation_failed',
        title: 'Ошибка валидации',
        status: 422,
        detail: 'Проверьте заполнение полей.',
        errors: [{ field: 'guestEmail', message: 'укажите корректный email' }],
      },
      response: new Response(),
    } as never);
    await openBookingForm();
    fireEvent.click(screen.getByRole('button', { name: 'Забронировать' }));

    expect(await screen.findByText('Проверьте заполнение полей.')).toBeInTheDocument();
    expect(screen.getByText('guestEmail: укажите корректный email')).toBeInTheDocument();
  });

  it('позволяет повторить запрос после ошибки сервера', async () => {
    vi.mocked(createBooking)
      .mockResolvedValueOnce({
        error: {
          type: 'internal_error',
          title: 'Ошибка сервера',
          status: 500,
          detail: 'Попробуйте позже.',
        },
        response: new Response(),
      } as never)
      .mockResolvedValueOnce({
        data: booking,
        error: undefined,
        response: new Response(),
      } as never);
    await openBookingForm();
    fireEvent.click(screen.getByRole('button', { name: 'Забронировать' }));

    expect(await screen.findByText('Попробуйте позже.')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }));

    await waitFor(() => {
      expect(createBooking).toHaveBeenCalledTimes(2);
    });
    expect(await screen.findByText('Вы забронировали звонок')).toBeInTheDocument();
  });
});

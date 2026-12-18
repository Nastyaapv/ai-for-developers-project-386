import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from './App';
import { listEventTypes, type EventType } from './client';
import { routes } from './routes';

vi.mock('./client', () => ({
  listEventTypes: vi.fn(),
  listAdminEventTypes: vi.fn(),
  createEventType: vi.fn(),
  updateEventType: vi.fn(),
  archiveEventType: vi.fn(),
  listEventTypeSlots: vi.fn(),
  createBooking: vi.fn(),
  listAdminBookings: vi.fn(),
  getBooking: vi.fn(),
}));

const demoTypes: EventType[] = [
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

beforeEach(() => {
  vi.mocked(listEventTypes).mockResolvedValue({
    data: demoTypes,
    error: undefined,
    response: new Response(),
  } as never);
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function renderAt(path: string) {
  return render(
    <MantineProvider>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </MantineProvider>,
  );
}

function expectHeading(name: string) {
  expect(screen.getByRole('heading', { level: 1, name })).toBeInTheDocument();
}

describe('главная страница', () => {
  it('рассказывает о сервисе и ведёт на страницу бронирования', () => {
    renderAt(routes.home);

    expectHeading('Календарь звонков');
    expect(screen.getByText(/гость выбирает слот и бронирует звонок/i)).toBeInTheDocument();
    expect(screen.getByText('Выберите тип встречи')).toBeInTheDocument();
    expect(screen.getByText('Выберите свободный слот')).toBeInTheDocument();
    expect(screen.getByText('Забронируйте звонок')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Забронировать' })).toHaveAttribute(
      'href',
      routes.booking,
    );
  });

  it('по кнопке открывает страницу бронирования', () => {
    renderAt(routes.home);

    fireEvent.click(screen.getByRole('link', { name: 'Забронировать' }));

    expectHeading('Бронирование');
  });
});

describe('страница бронирования', () => {
  it('открывается по прямому адресу и возвращает на главную', () => {
    renderAt(routes.booking);

    expectHeading('Бронирование');

    fireEvent.click(screen.getByRole('link', { name: 'На главную' }));

    expectHeading('Календарь звонков');
  });

  it('показывает активные типы встреч из SDK', async () => {
    renderAt(routes.booking);

    expect(await screen.findByText('Знакомство')).toBeInTheDocument();
    expect(screen.getByText('Короткий звонок')).toBeInTheDocument();
    expect(screen.getByText('15 мин')).toBeInTheDocument();
    expect(screen.getByText('Консультация')).toBeInTheDocument();
    expect(screen.getByText('30 мин')).toBeInTheDocument();
  });

  it('показывает пустое состояние', async () => {
    vi.mocked(listEventTypes).mockResolvedValue({
      data: [],
      error: undefined,
      response: new Response(),
    } as never);

    renderAt(routes.booking);

    expect(await screen.findByText('Пока нет активных типов встреч.')).toBeInTheDocument();
  });

  it('показывает ошибку загрузки и повторяет запрос', async () => {
    vi.mocked(listEventTypes).mockRejectedValueOnce(new Error('network'));

    renderAt(routes.booking);

    expect(await screen.findByText('Не удалось загрузить типы встреч')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }));

    await waitFor(() => {
      expect(screen.getByText('Знакомство')).toBeInTheDocument();
    });
  });
});

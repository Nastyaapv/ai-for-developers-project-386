import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  archiveEventType,
  createEventType,
  listAdminBookings,
  listAdminEventTypes,
  updateEventType,
  type AdminBooking,
  type EventType,
} from '../client';
import { AdminPage } from './AdminPage';

vi.mock('../client', () => ({
  listAdminEventTypes: vi.fn(),
  createEventType: vi.fn(),
  updateEventType: vi.fn(),
  archiveEventType: vi.fn(),
  listAdminBookings: vi.fn(),
}));

const activeType: EventType = {
  id: 'active-1',
  title: 'Знакомство',
  description: 'Короткий звонок',
  durationMinutes: 15,
  archived: false,
};

const archivedType: EventType = {
  id: 'archived-1',
  title: 'Старый формат',
  description: 'Больше не используется',
  durationMinutes: 45,
  archived: true,
};

const adminBookings: AdminBooking[] = [
  {
    id: 'booking-1',
    eventTypeId: 'active-1',
    eventTypeTitle: 'Знакомство',
    guestName: 'Иван',
    guestEmail: 'ivan@example.com',
    guestComment: 'Вопрос по проекту',
    start: '2026-12-14T10:00:00+03:00',
    end: '2026-12-14T10:15:00+03:00',
    createdAt: '2026-12-13T08:00:00+03:00',
  },
  {
    id: 'booking-2',
    eventTypeId: 'archived-1',
    eventTypeTitle: 'Старый формат',
    guestName: 'Мария',
    guestEmail: 'maria@example.com',
    start: '2026-12-15T12:00:00+03:00',
    end: '2026-12-15T12:45:00+03:00',
    createdAt: '2026-12-13T09:00:00+03:00',
  },
];

beforeEach(() => {
  vi.mocked(listAdminEventTypes).mockResolvedValue({
    data: [activeType, archivedType],
    error: undefined,
    response: new Response(),
  } as never);
  vi.mocked(createEventType).mockResolvedValue({
    data: activeType,
    error: undefined,
    response: new Response(),
  } as never);
  vi.mocked(updateEventType).mockResolvedValue({
    data: activeType,
    error: undefined,
    response: new Response(),
  } as never);
  vi.mocked(archiveEventType).mockResolvedValue({
    data: undefined,
    error: undefined,
    response: new Response(),
  } as never);
  vi.mocked(listAdminBookings).mockResolvedValue({
    data: adminBookings,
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
      <AdminPage />
    </MantineProvider>,
  );
}

describe('админка: типы встреч', () => {
  it('показывает активные и архивные типы', async () => {
    renderPage();

    expect(await screen.findByText('Знакомство')).toBeInTheDocument();
    expect(screen.getByText('15 мин')).toBeInTheDocument();
    expect(screen.getByText('Старый формат')).toBeInTheDocument();
    expect(screen.getByText('45 мин')).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Встречи' })).toBeInTheDocument();
  });

  it('создаёт тип встречи через модальное окно', async () => {
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Создать тип встречи' }));
    fireEvent.change(await screen.findByLabelText(/Название/), { target: { value: 'Новый тип' } });
    fireEvent.change(screen.getByLabelText(/Описание/), { target: { value: 'Описание' } });
    fireEvent.change(screen.getByLabelText(/Длительность, минут/), { target: { value: '40' } });
    fireEvent.click(screen.getByRole('button', { name: 'Сохранить' }));

    await waitFor(() => {
      expect(createEventType).toHaveBeenCalledWith({
        body: { title: 'Новый тип', description: 'Описание', durationMinutes: 40 },
      });
    });
    await waitFor(() => {
      expect(listAdminEventTypes).toHaveBeenCalledTimes(2);
    });
  });

  it('редактирует тип встречи', async () => {
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Редактировать' }));
    fireEvent.change(await screen.findByLabelText(/Название/), {
      target: { value: 'Обновлённое название' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Сохранить' }));

    await waitFor(() => {
      expect(updateEventType).toHaveBeenCalledWith({
        path: { id: 'active-1' },
        body: {
          title: 'Обновлённое название',
          description: 'Короткий звонок',
          durationMinutes: 15,
        },
      });
    });
  });

  it('показывает ошибку валидации в модальном окне', async () => {
    vi.mocked(createEventType).mockResolvedValue({
      error: {
        type: 'validation_failed',
        title: 'Ошибка валидации',
        status: 422,
        detail: 'Проверьте заполнение полей.',
        errors: [{ field: 'title', message: 'название обязательно' }],
      },
      response: new Response(),
    } as never);
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Создать тип встречи' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Сохранить' }));

    expect(await screen.findByText('Проверьте заполнение полей.')).toBeInTheDocument();
    expect(screen.getByText('title: название обязательно')).toBeInTheDocument();
  });

  it('архивирует тип после подтверждения', async () => {
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('button', { name: 'Архивировать' }));
    expect(
      await screen.findByText(/Тип «Знакомство» перестанет показываться гостям/),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Архивировать тип' }));

    await waitFor(() => {
      expect(archiveEventType).toHaveBeenCalledWith({ path: { id: 'active-1' } });
    });
  });
});

describe('админка: встречи', () => {
  it('показывает предстоящие встречи всех типов', async () => {
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('tab', { name: 'Встречи' }));

    expect(await screen.findByText('Иван')).toBeInTheDocument();
    expect(screen.getByText('ivan@example.com')).toBeInTheDocument();
    expect(screen.getByText('Вопрос по проекту')).toBeInTheDocument();
    expect(screen.getByText('Мария')).toBeInTheDocument();
    expect(screen.getByText('maria@example.com')).toBeInTheDocument();
    expect(screen.getAllByText('Старый формат').length).toBeGreaterThan(0);
    expect(screen.getByText('14.12.2026 10:00–10:15')).toBeInTheDocument();
    expect(screen.getByText('15.12.2026 12:00–12:45')).toBeInTheDocument();
  });

  it('показывает пустое состояние списка встреч', async () => {
    vi.mocked(listAdminBookings).mockResolvedValue({
      data: [],
      error: undefined,
      response: new Response(),
    } as never);
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('tab', { name: 'Встречи' }));

    expect(await screen.findByText('Предстоящих встреч нет.')).toBeInTheDocument();
  });

  it('показывает ошибку загрузки встреч и повторяет запрос', async () => {
    vi.mocked(listAdminBookings)
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce({
        data: adminBookings,
        error: undefined,
        response: new Response(),
      } as never);
    renderPage();
    await screen.findByText('Знакомство');

    fireEvent.click(screen.getByRole('tab', { name: 'Встречи' }));
    expect(await screen.findByText('Не удалось загрузить встречи')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }));
    expect(await screen.findByText('Иван')).toBeInTheDocument();
  });
});

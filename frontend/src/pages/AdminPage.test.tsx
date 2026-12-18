import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  archiveEventType,
  createEventType,
  listAdminEventTypes,
  updateEventType,
  type EventType,
} from '../client';
import { AdminPage } from './AdminPage';

vi.mock('../client', () => ({
  listAdminEventTypes: vi.fn(),
  createEventType: vi.fn(),
  updateEventType: vi.fn(),
  archiveEventType: vi.fn(),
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

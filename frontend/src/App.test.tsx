import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from './App';

afterEach(cleanup);

function renderAt(path: string) {
  return render(
    <MantineProvider>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </MantineProvider>,
  );
}

describe('главная страница', () => {
  it('рассказывает о сервисе и ведёт на страницу бронирования', () => {
    renderAt('/');

    expect(
      screen.getByRole('heading', { level: 1, name: 'Календарь звонков' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/гость выбирает слот и бронирует звонок/i)).toBeInTheDocument();
    expect(screen.getByText('Выберите тип встречи')).toBeInTheDocument();
    expect(screen.getByText('Выберите свободный слот')).toBeInTheDocument();
    expect(screen.getByText('Забронируйте звонок')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Забронировать' })).toHaveAttribute('href', '/booking');
  });

  it('по кнопке открывает страницу бронирования', () => {
    renderAt('/');

    fireEvent.click(screen.getByRole('link', { name: 'Забронировать' }));

    expect(screen.getByRole('heading', { level: 1, name: 'Бронирование' })).toBeInTheDocument();
  });
});

describe('страница бронирования', () => {
  it('открывается по прямому адресу и возвращает на главную', () => {
    renderAt('/booking');

    expect(screen.getByRole('heading', { level: 1, name: 'Бронирование' })).toBeInTheDocument();

    fireEvent.click(screen.getByRole('link', { name: 'На главную' }));

    expect(
      screen.getByRole('heading', { level: 1, name: 'Календарь звонков' }),
    ).toBeInTheDocument();
  });
});

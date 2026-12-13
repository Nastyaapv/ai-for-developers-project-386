import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { MantineProvider } from '@mantine/core';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from './App';
import { routes } from './routes';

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
});

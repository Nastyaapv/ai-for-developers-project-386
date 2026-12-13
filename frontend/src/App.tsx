import { Route, Routes } from 'react-router-dom';
import { BookingPage } from './pages/BookingPage';
import { HomePage } from './pages/HomePage';
import { routes } from './routes';

export function App() {
  return (
    <Routes>
      <Route path={routes.home} element={<HomePage />} />
      <Route path={routes.booking} element={<BookingPage />} />
    </Routes>
  );
}

import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import './index.css';
import { AuthProvider } from './context/AuthContext';
import SportsHome from './SportsHome.jsx';
import CheckoutSuccess from './components/CheckoutSuccess.jsx';
import CreditsPage from './CreditsPage.jsx';
import OverlayPage from './OverlayPage.jsx';
import OverlayStandingsPage from './OverlayStandingsPage.jsx';
import TwitchAuthPage from './TwitchAuthPage.jsx';

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<SportsHome />} />
          <Route path="/overlay" element={<OverlayPage />} />
          <Route path="/overlay/standings" element={<OverlayStandingsPage />} />
          <Route path="/credits" element={<CreditsPage />} />
          <Route path="/credits/success" element={<CheckoutSuccess />} />
          <Route path="/login" element={<TwitchAuthPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  </StrictMode>,
);

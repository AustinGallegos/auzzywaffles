import { Navigate, useNavigate } from 'react-router-dom';
import { API_BASE_URL } from './config';
import { useAuthState } from './context/AuthContext';
import logoMain from './assets/auzzywaffles-logo.png';
import './LoginPage.css';
import SupportFooter from './components/SupportFooter.jsx';

function TwitchAuthPage() {
  const navigate = useNavigate();
  const { loggedIn } = useAuthState();

  if (loggedIn) {
    return <Navigate to="/" replace />;
  }

  const handleContinue = () => {
    window.location.href = `${API_BASE_URL}/auth/twitch/start`;
  };

  return (
    <div className="authPageLayout">
      <div className="authPage">
        <div className="authPage__formPanel">
          <div className="authPage__form">
            <div>
              <h1 className="authPage__title">Continue with Twitch</h1>
              <p className="authPage__subtitle">Use your Twitch account to sign in and play.</p>
            </div>

            <button
              type="button"
              className="authPage__primaryButton authPage__primaryButton--twitch"
              onClick={handleContinue}
            >
              Continue with Twitch
            </button>

            <button
              type="button"
              className="authPage__secondaryButton authPage__secondaryButton--twitch"
              onClick={() => navigate('/')}
            >
              Back
            </button>
          </div>
        </div>
        <div className="authPage__visualPanel" aria-hidden="true">
          <div className="authPage__logoWrapper">
            <img src={logoMain} alt="AuzzyWaffles" className="authPage__logoImage" />
          </div>
        </div>
      </div>
      <SupportFooter tone="dark" className="supportFooter--login" />
    </div>
  );
}

export default TwitchAuthPage;

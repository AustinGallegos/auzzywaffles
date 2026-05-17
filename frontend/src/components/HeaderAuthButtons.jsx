import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import api from '../api';
import { useAuthDispatch, useAuthState } from '../context/AuthContext';
import BalanceDisplay from './BalanceDisplay.jsx';
import NotificationsBell from './NotificationsBell.jsx';

function HeaderAuthButtons({
  className = '',
  onLogout,
}) {
  const { loggedIn, username } = useAuthState();
  const dispatch = useAuthDispatch();
  const navigate = useNavigate();
  const [logoutError, setLogoutError] = useState('');

  const displayName = username || 'Player';

  const classes = ['headerAuthButtons'];
  if (loggedIn) {
    classes.push('headerAuthButtons--loggedIn');
  }
  if (className) {
    classes.push(className);
  }

  const handleLogoutClick = async () => {
    if (typeof onLogout === 'function') {
      await onLogout();
      return;
    }

    try {
      await api.post('/logout');
      setLogoutError('');
    } catch (err) {
      console.error(err);
      setLogoutError(err.response?.data?.error || 'Failed to log out. Please try again.');
      return;
    }

    dispatch({ type: 'LOGOUT' });
    navigate('/', { replace: true });
  };

  if (!loggedIn) {
    return (
      <div className={classes.join(' ')}>
        <button
          type="button"
          className="headerAuthButtons__primary"
          onClick={() => navigate('/login')}
        >
          Continue with Twitch
        </button>
      </div>
    );
  }

  return (
    <div className={classes.join(' ')}>
      <p className="headerAuthButtons__signedIn">
        Signed in as <span className="headerAuthButtons__username">{displayName}</span>
      </p>
      <div className="headerAuthButtons__userActions">
        <NotificationsBell loggedIn={loggedIn} />
        <BalanceDisplay />
        <button
          type="button"
          className="logoutBtn"
          onClick={handleLogoutClick}
        >
          Logout
        </button>
      </div>
      {logoutError && (
        <p className="authError" role="alert">
          {logoutError}
        </p>
      )}
    </div>
  );
}

export default HeaderAuthButtons;

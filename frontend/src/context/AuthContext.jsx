/* eslint-disable react-refresh/only-export-components */
import { createContext, useReducer, useContext, useEffect, useRef } from 'react';
import api from '../api';
import { getCookie } from '../utils/cookies';

const AuthStateContext = createContext();
const AuthDispatchContext = createContext();

const initialState = {
  loggedIn: false,
  username: null,
  csrfToken: null,
  balance: 0,
  isAdmin: false,
  isSessionChecked: false,
};

function authReducer(state, action) {
  switch (action.type) {
    case 'LOGIN_SUCCESS':
      return {
        loggedIn: true,
        username: action.username,
        csrfToken: action.csrfToken,
        balance: action.balance,
        isAdmin: Boolean(action.isAdmin),
        isSessionChecked: true,
      };
    case 'UPDATE_BALANCE':
      return {
        ...state,
        balance: action.balance,
      };
    case 'UPDATE_USERNAME':
      return {
        ...state,
        username: action.username,
      };
    case 'LOGOUT':
      return {
        ...initialState,
        isSessionChecked: true,
      };
    case 'SESSION_CHECKED':
      if (state.isSessionChecked) {
        return state;
      }
      return {
        ...state,
        isSessionChecked: true,
      };
    default:
      return state;
  }
}

export function AuthProvider({ children }) {
  const [state, dispatch] = useReducer(authReducer, initialState);
  const { loggedIn, isSessionChecked } = state;
  const stateRef = useRef(state);
  stateRef.current = state;
  const interceptorRef = useRef(null);

  useEffect(() => {
    interceptorRef.current = api.interceptors.request.use((config) => {
      const method = config.method?.toLowerCase();
      if (['post', 'put', 'patch', 'delete'].includes(method)) {
        const token = stateRef.current.csrfToken || getCookie('csrf_token');
        if (token) {
          const headers = config.headers ?? {};
          if (typeof headers.set === 'function') {
            headers.set('X-CSRF-Token', token);
          } else {
            headers['X-CSRF-Token'] = token;
          }
          config.headers = headers;
        }
      }
      return config;
    });

    return () => {
      if (interceptorRef.current !== null) {
        api.interceptors.request.eject(interceptorRef.current);
        interceptorRef.current = null;
      }
    };
  }, []);

  useEffect(() => {
    if (loggedIn || isSessionChecked) {
      return;
    }

    let cancelled = false;

    const fetchSession = async () => {
      const token = getCookie('csrf_token');
      if (!token) {
        if (!cancelled && !stateRef.current.loggedIn) {
          dispatch({ type: 'SESSION_CHECKED' });
        }
        return;
      }
      try {
        const sessionRes = await api.get('/session');
        if (!cancelled && !stateRef.current.loggedIn && sessionRes?.data?.username) {
          dispatch({
            type: 'LOGIN_SUCCESS',
            username: sessionRes.data.username,
            balance: sessionRes.data.balance,
            csrfToken: token,
            isAdmin: sessionRes.data.isAdmin,
          });
          return;
        }
      } catch (error) {
        if (
          !cancelled &&
          !(error.response && (error.response.status === 401 || error.response.status === 404))
        ) {
          console.error('Failed to fetch session', error);
        }
      }

      if (!cancelled && !stateRef.current.loggedIn) {
        dispatch({ type: 'SESSION_CHECKED' });
      }
    };

    fetchSession();

    return () => {
      cancelled = true;
    };
  }, [loggedIn, isSessionChecked, dispatch]);
  return (
    <AuthStateContext.Provider value={state}>
      <AuthDispatchContext.Provider value={dispatch}>
        {children}
      </AuthDispatchContext.Provider>
    </AuthStateContext.Provider>
  );
}

export function useAuthState() {
  const context = useContext(AuthStateContext);
  if (context === undefined) {
    throw new Error('useAuthState must be used within an AuthProvider');
  }
  return context;
}

export function useAuthDispatch() {
  const context = useContext(AuthDispatchContext);
  if (context === undefined) {
    throw new Error('useAuthDispatch must be used within an AuthProvider');
  }
  return context;
}

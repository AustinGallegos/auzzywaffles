import { render } from "@testing-library/react";
import { useEffect } from "react";
import { MemoryRouter } from "react-router-dom";
import { AuthProvider, useAuthDispatch } from "../context/AuthContext.jsx";

function AuthBootstrap({ authState, children }) {
  const dispatch = useAuthDispatch();

  useEffect(() => {
    if (!authState?.loggedIn) {
      return;
    }

    dispatch({
      type: "LOGIN_SUCCESS",
      username: authState.username ?? "alice",
      csrfToken: authState.csrfToken ?? "token",
      balance: authState.balance ?? 200,
      isAdmin: authState.isAdmin ?? false,
    });
  }, [authState, dispatch]);

  return children;
}

export function renderWithProviders(
  ui,
  {
    initialEntries = ["/"],
    withRouter = true,
    authState = null,
  } = {},
) {
  const content = (
    <AuthProvider>
      <AuthBootstrap authState={authState}>{ui}</AuthBootstrap>
    </AuthProvider>
  );

  if (!withRouter) {
    return render(content);
  }

  return render(
    <MemoryRouter initialEntries={initialEntries}>{content}</MemoryRouter>,
  );
}

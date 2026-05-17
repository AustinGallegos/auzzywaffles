import { useAuthState } from '../context/AuthContext';
import { formatDollars } from '../utils/money';

export default function BalanceDisplay() {
  const { loggedIn, balance } = useAuthState();
  if (!loggedIn) return null;
  return (
    <div className="balanceDisplay">
      <span className="balanceDisplay__label">Stockpile</span>
      <span className="balanceDisplay__value">{formatDollars(balance)}</span>
    </div>
  );
}

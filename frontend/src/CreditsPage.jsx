import { useLocation, useNavigate } from 'react-router-dom';
import BuyCreditsPage from './components/BuyCreditsPage.jsx';

function CreditsPage() {
  const navigate = useNavigate();
  const location = useLocation();
  const from = location.state?.from;

  const handleBack = () => {
    if (typeof from === 'string' && from.length > 0) {
      navigate(from);
    } else {
      navigate('/');
    }
  };

  return <BuyCreditsPage onBack={handleBack} />;
}

export default CreditsPage;

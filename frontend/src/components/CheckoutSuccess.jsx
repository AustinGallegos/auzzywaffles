import Logo from './Logo.jsx';
import HeaderAuthButtons from './HeaderAuthButtons.jsx';
import SupportFooter from './SupportFooter.jsx';

export default function CheckoutSuccess() {
  return (
    <div className="appShell">
      <div className="appShell__backdrop" aria-hidden="true" />
      <div className="container checkoutSuccess">
        <header className="appHeader checkoutSuccess__header">
          <Logo />
          <div className="appHeader__actions">
            <HeaderAuthButtons />
          </div>
        </header>
        <section className="checkoutSuccess__content glassCard">
          <h1 className="checkoutSuccess__title">Purchase Successful</h1>
          <p className="checkoutSuccess__message">
            Thank you for your purchase! Your refreshed stockpile will be available
            shortly.
          </p>
        </section>

        <SupportFooter />
      </div>
    </div>
  );
}

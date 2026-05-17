function SupportFooter({ tone = 'default', className = '' }) {
  const toneClass = tone === 'dark' ? 'supportFooter--dark' : '';
  const classes = ['supportFooter'];
  if (toneClass) {
    classes.push(toneClass);
  }
  if (className) {
    classes.push(className);
  }

  return (
    <footer className={classes.join(' ')}>
      Need support? Email{' '}
      <a href="mailto:support@auzzywaffles.com">support@auzzywaffles.com</a>
    </footer>
  );
}

export default SupportFooter;

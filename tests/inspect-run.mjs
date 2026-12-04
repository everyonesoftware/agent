export function inspectRun(js, selector = '.inspect-run', index = 0) {
  return js(`(() => {
    const button = [...document.querySelectorAll(${JSON.stringify(selector)})].at(${index});
    if (!button?.getClientRects().length) throw new Error('Inspect run is not visible');
    button.click();
  })()`);
}

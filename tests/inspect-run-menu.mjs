export function inspectRunFromMenu(js, selector = '.inspect-run', index = 0) {
  return js(`(() => {
    const item = [...document.querySelectorAll(${JSON.stringify(selector)})].at(${index});
    const menu = item?.closest('[role="menu"]');
    if (!menu) throw new Error('Run inspection is not in a message menu');
    if (menu.hidden) document.querySelector('[aria-controls="' + menu.id + '"]').click();
    if (!item.getClientRects().length) throw new Error('Inspect run is not visible');
    item.click();
  })()`);
}

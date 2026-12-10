import { chromium } from 'playwright-chromium'

const base = new URL(process.argv[2] || 'http://localhost:3030/')
const slideURL = number => new URL(String(number), base).href
const browser = await chromium.launch()

async function inspect(layout) {
  await Promise.all([...layout.querySelectorAll('img')].map(image => image.decode()))
  await document.fonts.ready
  const bounds = layout.closest('[data-slidev-no]').getBoundingClientRect()
  const clips = value => ['auto', 'scroll', 'hidden', 'clip'].includes(value)
  for (const element of [layout, ...layout.querySelectorAll('*')]) {
    if (element.closest('.katex-mathml')) continue
    const rect = element.getBoundingClientRect()
    const style = getComputedStyle(element)
    if (!rect.width || !rect.height || style.visibility === 'hidden') continue
    const outside = rect.top < bounds.top - 1 || rect.left < bounds.left - 1 ||
                    rect.bottom > bounds.bottom + 1 || rect.right > bounds.right + 1
    const overflowX = (element === layout || clips(style.overflowX)) && element.scrollWidth > element.clientWidth + 1
    const overflowY = (element === layout || clips(style.overflowY)) && element.scrollHeight > element.clientHeight + 1
    if (outside || overflowX || overflowY) {
      return element.tagName.toLowerCase() + ' (' + (layout.querySelector('h1')?.textContent || 'untitled') + ')'
    }
  }
}

try {
  const page = await browser.newPage()
  await page.goto(slideURL(1))
  const count = Number(await page.locator('#slide-content [data-slide-count]').first().getAttribute('data-slide-count'))
  if (!Number.isInteger(count) || count < 1) throw new Error('Unable to read the Slidev deck length.')
  for (let number = 1; number <= count; number++) {
    if (number > 1) await page.goto(slideURL(number))
    const layout = page.locator('#slide-content [data-slidev-no="' + number + '"] .slidev-layout').first()
    const problem = await layout.evaluate(inspect)
    if (problem) {
      console.error('Slide ' + number + ' overflows near ' + problem)
      process.exitCode = 1
    }
  }
  if (!process.exitCode) console.log('All ' + count + ' slides fit.')
} finally {
  await browser.close()
}

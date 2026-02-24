import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test('app loads and shows header', async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  await expect(page.locator('header')).toBeVisible()
  await expect(page.locator('.app-title')).toHaveText('taipir')
})

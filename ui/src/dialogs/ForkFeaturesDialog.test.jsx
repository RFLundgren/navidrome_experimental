import * as React from 'react'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { describe, it, expect, vi, afterEach } from 'vitest'
import en from '../i18n/en.json'
import { FORK_HELP_SECTIONS, toLines, toParts } from './forkHelpArticles'
import { ForkFeaturesDialog } from './ForkFeaturesDialog'

const lookup = (key) =>
  key.split('.').reduce((obj, part) => (obj ? obj[part] : undefined), en)

vi.mock('react-admin', () => ({
  useTranslate: () => (key, options) => {
    const value = lookup(key)
    if (typeof value === 'string') return value
    return options && '_' in options ? options._ : key
  },
}))

describe('Fork Features help articles', () => {
  afterEach(cleanup)

  it('has text for every section, article and task', () => {
    FORK_HELP_SECTIONS.forEach((section) => {
      expect(lookup(`forkFeatures.sections.${section.key}`)).toBeTruthy()
      section.articles.forEach(({ key, tasks }) => {
        expect(lookup(`forkFeatures.${key}.title`), key).toBeTruthy()
        expect(lookup(`forkFeatures.${key}.overview`), key).toBeTruthy()
        tasks.forEach((task) => {
          expect(lookup(`forkFeatures.${key}.${task}.title`)).toBeTruthy()
          expect(
            toLines(lookup(`forkFeatures.${key}.${task}.steps`)).length,
            `${key}.${task}`,
          ).toBeGreaterThan(0)
        })
      })
    })
  })

  it('splits steps into lines and bold parts', () => {
    expect(toLines('one\n\n two \n')).toEqual(['one', 'two'])
    expect(toParts('Click **Save** now')).toEqual([
      { text: 'Click ', bold: false },
      { text: 'Save', bold: true },
      { text: ' now', bold: false },
    ])
  })

  it('opens an article and shows its numbered steps', () => {
    render(<ForkFeaturesDialog open={true} onClose={() => {}} />)
    fireEvent.click(screen.getByText(en.forkFeatures.playlistGroups.title))
    const article = screen.getByTestId('fork-help-playlistGroups')
    expect(article.querySelectorAll('ol li').length).toBeGreaterThan(3)
    expect(article.querySelector('strong')).not.toBeNull()
  })

  it('filters articles by search words', () => {
    render(<ForkFeaturesDialog open={true} onClose={() => {}} />)
    fireEvent.change(screen.getByLabelText(en.forkFeatures.searchPlaceholder), {
      target: { value: 'retention podcast' },
    })
    expect(screen.queryByTestId('fork-help-podcasts')).toBeNull()
    fireEvent.change(screen.getByLabelText(en.forkFeatures.searchPlaceholder), {
      target: { value: 'podcast episodes' },
    })
    expect(screen.getByTestId('fork-help-podcasts')).toBeTruthy()
    expect(screen.queryByTestId('fork-help-genreMerge')).toBeNull()
    fireEvent.change(screen.getByLabelText(en.forkFeatures.searchPlaceholder), {
      target: { value: 'zzzz-nothing' },
    })
    expect(screen.getByText(en.forkFeatures.noResults)).toBeTruthy()
  })
})

import React from 'react'
import { render } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { FilterableSongSection } from './FilterableSongSection'

const { fields } = vi.hoisted(() => ({ fields: [] }))

vi.mock('react-admin', () => ({
  ReferenceManyField: (props) => {
    fields.push(props)
    return null
  },
  Datagrid: () => null,
  TextField: () => null,
  useTranslate: () => (key) => key,
}))

describe('FilterableSongSection', () => {
  beforeEach(() => {
    fields.length = 0
  })

  it('caches sections that differ only in sort separately', () => {
    const section = (field) => (
      <FilterableSongSection
        target="genre_id"
        baseFilter={{ genre_id: '1' }}
        sort={{ field, order: 'DESC' }}
        rowClick={() => false}
      />
    )

    render(
      <>
        {section('play_count')}
        {section('recently_added')}
      </>,
    )

    expect(new Set(fields.map((f) => f.resource)).size).toBe(2)
  })
})

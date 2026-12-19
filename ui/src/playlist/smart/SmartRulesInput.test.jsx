import React from 'react'
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { Form } from 'react-final-form'
import { SmartRulesInput } from './SmartRulesInput'

const previewSmartPlaylist = vi.fn()
const dataProvider = { previewSmartPlaylist }

vi.mock('../../dataProvider', () => ({
  useDirectDataProvider: () => dataProvider,
}))

vi.mock('react-admin', async () => {
  const { useField } = await import('react-final-form')
  return {
    useTranslate: () => (key, opts) =>
      opts && opts.smart_count !== undefined
        ? `${key}:${opts.smart_count}`
        : key,
    useGetList: () => ({
      data: { 'pls-1': { id: 'pls-1', name: 'Road trip' } },
      ids: ['pls-1'],
    }),
    useInput: ({ source, validate }) => useField(source, { validate }),
  }
})

let formValues
const renderInput = (initialRules) =>
  render(
    <Form
      onSubmit={() => {}}
      initialValues={{ rules: initialRules }}
      render={({ values }) => {
        formValues = values
        return <SmartRulesInput source="rules" />
      }}
    />,
  )

describe('<SmartRulesInput />', () => {
  beforeEach(() => {
    previewSmartPlaylist.mockReset()
    previewSmartPlaylist.mockResolvedValue({
      data: {
        count: 2,
        tracks: [
          {
            id: 's1',
            title: 'So What',
            artist: 'Miles Davis',
            album: 'Kind of Blue',
            duration: 562,
          },
        ],
      },
    })
  })

  it('shows the existing rules and previews the matching songs', async () => {
    renderInput({ all: [{ contains: { title: 'so' } }], sort: 'title' })
    expect(screen.getAllByTestId('smart-rule')).toHaveLength(1)
    expect(screen.getByDisplayValue('so')).toBeTruthy()

    await waitFor(() => expect(screen.getByText('So What')).toBeTruthy(), {
      timeout: 2000,
    })
    expect(previewSmartPlaylist).toHaveBeenCalledTimes(1)
    expect(previewSmartPlaylist.mock.calls[0][0]).toEqual({
      all: [{ contains: { title: 'so' } }],
      sort: 'title',
    })
    expect(
      screen.getByText(
        /resources\.playlist\.smart\.labels\.matches:2 resources\.playlist\.smart\.labels\.showingFirst:1/,
      ),
    ).toBeTruthy()
  })

  it('starts a new playlist with default rules and waits for a value before previewing', async () => {
    renderInput(undefined)
    await waitFor(() =>
      expect(formValues.rules).toEqual({
        all: [{ is: { genre: '' } }],
        sort: 'title',
        order: 'asc',
      }),
    )
    expect(
      screen.getByText('resources.playlist.smart.labels.previewIncomplete'),
    ).toBeTruthy()
    expect(previewSmartPlaylist).not.toHaveBeenCalled()
  })

  it('writes edits back to the form', async () => {
    renderInput({ all: [{ contains: { title: 'so' } }] })
    fireEvent.change(screen.getByDisplayValue('so'), {
      target: { value: 'blue' },
    })
    expect(formValues.rules).toEqual({ all: [{ contains: { title: 'blue' } }] })

    fireEvent.click(
      screen.getByText('resources.playlist.smart.actions.addRule'),
    )
    expect(screen.getAllByTestId('smart-rule')).toHaveLength(2)
    expect(formValues.rules.all).toHaveLength(2)

    const second = screen.getAllByTestId('smart-rule')[1]
    fireEvent.click(within(second).getByLabelText('remove rule'))
    expect(formValues.rules).toEqual({ all: [{ contains: { title: 'blue' } }] })
  })

  it('adds a nested group', () => {
    renderInput({ all: [{ contains: { title: 'so' } }] })
    fireEvent.click(
      screen.getByText('resources.playlist.smart.actions.addGroup'),
    )
    expect(screen.getAllByTestId('smart-group')).toHaveLength(2)
    expect(formValues.rules.all[1]).toEqual({ any: [{ is: { genre: '' } }] })
  })

  it('edits the same rules as text', () => {
    renderInput({ all: [{ contains: { title: 'so' } }] })
    fireEvent.click(
      screen.getByLabelText('resources.playlist.smart.labels.editAsText'),
    )
    const box = screen.getByDisplayValue(/"contains"/)
    fireEvent.change(box, {
      target: { value: '{"any":[{"gt":{"rating":3}}]}' },
    })
    expect(formValues.rules).toEqual({ any: [{ gt: { rating: 3 } }] })

    fireEvent.change(box, { target: { value: '{"any":[' } })
    expect(
      screen.getByText('resources.playlist.smart.errors.badJson'),
    ).toBeTruthy()
    expect(formValues.rules).toEqual({ any: [{ gt: { rating: 3 } }] })
  })
})

import React, { useMemo, useState } from 'react'
import PropTypes from 'prop-types'
import Dialog from '@material-ui/core/Dialog'
import Accordion from '@material-ui/core/Accordion'
import AccordionSummary from '@material-ui/core/AccordionSummary'
import AccordionDetails from '@material-ui/core/AccordionDetails'
import Typography from '@material-ui/core/Typography'
import TextField from '@material-ui/core/TextField'
import InputAdornment from '@material-ui/core/InputAdornment'
import { MdExpandMore, MdSearch } from 'react-icons/md'
import { useTranslate } from 'react-admin'
import { makeStyles } from '@material-ui/core/styles'
import { DialogTitle } from './DialogTitle'
import { DialogContent } from './DialogContent'
import { FORK_HELP_SECTIONS, toLines, toParts } from './forkHelpArticles'

const useStyles = makeStyles((theme) => ({
  intro: {
    marginBottom: theme.spacing(2),
  },
  search: {
    marginBottom: theme.spacing(2),
  },
  section: {
    marginTop: theme.spacing(3),
    marginBottom: theme.spacing(1),
    fontWeight: 600,
    '&:first-of-type': {
      marginTop: 0,
    },
  },
  articleBody: {
    width: '100%',
  },
  overview: {
    marginBottom: theme.spacing(2),
  },
  taskTitle: {
    fontWeight: 600,
    marginTop: theme.spacing(1),
  },
  list: {
    marginTop: theme.spacing(0.5),
    marginBottom: theme.spacing(1.5),
    paddingLeft: theme.spacing(3),
    '& li': {
      marginBottom: theme.spacing(0.5),
    },
  },
  tipsTitle: {
    fontWeight: 600,
  },
  empty: {
    marginTop: theme.spacing(2),
  },
}))

const RichText = ({ text }) =>
  toParts(text).map((part, i) =>
    part.bold ? <strong key={i}>{part.text}</strong> : part.text,
  )

const StepList = ({ lines, ordered, className }) => {
  const List = ordered ? 'ol' : 'ul'
  return (
    <List className={className}>
      {lines.map((line, i) => (
        <Typography key={i} component="li" variant="body2">
          <RichText text={line} />
        </Typography>
      ))}
    </List>
  )
}

// Builds the translated text of every article once, so the search can look through it.
const useArticles = (translate) =>
  useMemo(
    () =>
      FORK_HELP_SECTIONS.map((section) => ({
        key: section.key,
        title: translate(`forkFeatures.sections.${section.key}`),
        articles: section.articles.map(({ key, tasks }) => ({
          key,
          title: translate(`forkFeatures.${key}.title`),
          overview: translate(`forkFeatures.${key}.overview`),
          tasks: tasks.map((task) => ({
            key: task,
            title: translate(`forkFeatures.${key}.${task}.title`),
            steps: toLines(translate(`forkFeatures.${key}.${task}.steps`)),
          })),
          tips: toLines(translate(`forkFeatures.${key}.tips`, { _: '' })),
        })),
      })),
    [translate],
  )

const articleText = (article) =>
  [
    article.title,
    article.overview,
    ...article.tasks.flatMap((task) => [task.title, ...task.steps]),
    ...article.tips,
  ]
    .join(' ')
    .replace(/\*\*/g, '')
    .toLowerCase()

export const ForkFeaturesDialog = ({ open, onClose }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const sections = useArticles(translate)
  const [query, setQuery] = useState('')
  const [expanded, setExpanded] = useState(null)

  const filtered = useMemo(() => {
    const words = query.trim().toLowerCase().split(/\s+/).filter(Boolean)
    if (words.length === 0) return sections
    return sections
      .map((section) => ({
        ...section,
        articles: section.articles.filter((article) => {
          const text = articleText(article)
          return words.every((word) => text.includes(word))
        }),
      }))
      .filter((section) => section.articles.length > 0)
  }, [sections, query])

  const handleClose = () => {
    setQuery('')
    setExpanded(null)
    onClose()
  }

  return (
    <Dialog
      onClose={handleClose}
      aria-labelledby="fork-features-dialog-title"
      open={open}
      fullWidth={true}
      maxWidth={'md'}
    >
      <DialogTitle id="fork-features-dialog-title" onClose={handleClose}>
        {translate('forkFeatures.title')}
      </DialogTitle>
      <DialogContent dividers>
        <Typography variant="body2" className={classes.intro}>
          {translate('forkFeatures.intro')}
        </Typography>
        <TextField
          className={classes.search}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={translate('forkFeatures.searchPlaceholder')}
          variant="outlined"
          size="small"
          fullWidth
          inputProps={{
            'aria-label': translate('forkFeatures.searchPlaceholder'),
          }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start">
                <MdSearch size={20} />
              </InputAdornment>
            ),
          }}
        />
        {filtered.length === 0 && (
          <Typography variant="body2" className={classes.empty}>
            {translate('forkFeatures.noResults')}
          </Typography>
        )}
        {filtered.map((section) => (
          <React.Fragment key={section.key}>
            <Typography
              variant="overline"
              component="h3"
              className={classes.section}
            >
              {section.title}
            </Typography>
            {section.articles.map((article) => (
              <Accordion
                key={article.key}
                expanded={expanded === article.key}
                onChange={(e, isOpen) =>
                  setExpanded(isOpen ? article.key : null)
                }
                TransitionProps={{ unmountOnExit: true }}
                data-testid={`fork-help-${article.key}`}
              >
                <AccordionSummary expandIcon={<MdExpandMore />}>
                  <Typography variant="subtitle1">{article.title}</Typography>
                </AccordionSummary>
                <AccordionDetails>
                  <div className={classes.articleBody}>
                    <Typography variant="body2" className={classes.overview}>
                      <RichText text={article.overview} />
                    </Typography>
                    {article.tasks.map((task) => (
                      <div key={task.key}>
                        <Typography
                          variant="body2"
                          className={classes.taskTitle}
                        >
                          {task.title}
                        </Typography>
                        <StepList
                          lines={task.steps}
                          ordered={task.steps.length > 1}
                          className={classes.list}
                        />
                      </div>
                    ))}
                    {article.tips.length > 0 && (
                      <>
                        <Typography
                          variant="body2"
                          className={classes.tipsTitle}
                        >
                          {translate('forkFeatures.tipsLabel')}
                        </Typography>
                        <StepList
                          lines={article.tips}
                          ordered={false}
                          className={classes.list}
                        />
                      </>
                    )}
                  </div>
                </AccordionDetails>
              </Accordion>
            ))}
          </React.Fragment>
        ))}
      </DialogContent>
    </Dialog>
  )
}

ForkFeaturesDialog.propTypes = {
  open: PropTypes.bool.isRequired,
  onClose: PropTypes.func.isRequired,
}

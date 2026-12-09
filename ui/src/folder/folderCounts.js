// What a folder card says it holds: its direct subfolders and songs, whichever it has.
export const folderCounts = (record, translate) => {
  const parts = []
  if (record.numSubfolders > 0) {
    parts.push(
      `${record.numSubfolders} ${translate('resources.folder.name', {
        smart_count: record.numSubfolders,
      })}`,
    )
  }
  if (record.numAudioFiles > 0) {
    parts.push(
      `${record.numAudioFiles} ${translate('resources.song.name', {
        smart_count: record.numAudioFiles,
      })}`,
    )
  }
  return parts.join(' · ')
}

import type { SkillsResponse } from '../../../generated/api';
import { pluginResourceFetch } from '../domain/client';

/**
 * Custom skills loaded by the plugin backend from the configured remote skills bundle (`skillsBundleUrl`).
 * Separate from the skill catalog, which the session core uses without @grafana/runtime.
 */
export function fetchDirectorySkills(): Promise<SkillsResponse> {
  return pluginResourceFetch<SkillsResponse>('/skills');
}

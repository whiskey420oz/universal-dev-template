package com.freshstartaegis.core.domain;

/**
 * Kind of async exposure-scan job (RL04 section 1: Amass/Nuclei/Naabu async exposure-scan job port;
 * out of real-time pipeline scope).
 */
public enum ScanKind {
  AMASS,
  NUCLEI,
  NAABU
}

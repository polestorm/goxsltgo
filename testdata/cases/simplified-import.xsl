<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <!-- moduł importowany i dołączany może być arkuszem uproszczonym (2.6.1, 2.6.2); jego szablon dla /
       przegrywa z szablonem dla / tego modułu w imporcie, a apply-imports go woła -->
  <xsl:import href="simplified.xsl"/>
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/"><wrap><xsl:apply-imports/></wrap></xsl:template>
</xsl:stylesheet>

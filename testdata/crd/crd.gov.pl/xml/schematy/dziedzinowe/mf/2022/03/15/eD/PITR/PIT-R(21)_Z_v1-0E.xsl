<?xml version="1.0" encoding="UTF-8"?>
<xsl:stylesheet xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:zr="http://crd.gov.pl/xml/schematy/dziedzinowe/mf/2022/03/15/eD/PITR/" version="1.0">
	<xsl:import href="http://crd.gov.pl/xml/schematy/dziedzinowe/mf/2022/03/15/eD/DefinicjeSzablony/WspolneSzablonyWizualizacji_v13-0E.xsl"/>
	<xsl:output method="html" encoding="UTF-8" indent="yes" version="4.01" doctype-public="-//W3C//DTD HTML 4.01//EN" doctype-system="http://www.w3.org/TR/html4/strict.dtd"/>
	<xsl:template name="TytulDokumentu">
    INFORMACJA O WYPŁACONYCH PODATNIKOWI KWOTACH Z TYTUŁU PEŁNIENIA OBOWIĄZKÓW
    SPOŁECZNYCH I OBYWATELSKICH W ROKU
  </xsl:template>
	<xsl:template name="StyleDlaFormularza">
		<style type="text/css">
      .tlo-formularza { background-color:#D3D3D3; font-size:1.0em; }
      .niewypelnianeopisy {font-weight: bold}
    </style>
	</xsl:template>
	<xsl:template match="zr:Deklaracja">
		<xsl:call-template name="Body">
			<xsl:with-param name="naglowek" select="zr:Naglowek"/>
			<xsl:with-param name="deklaracja" select="current()"/>
			<xsl:with-param name="Podmiot1" select="zr:Podmiot1"/>
			<xsl:with-param name="Podmiot2" select="zr:Podmiot2"/>
			<xsl:with-param name="PozycjeSzczegolowe" select="zr:PozycjeSzczegolowe"/>
		</xsl:call-template>
		<xsl:apply-templates select="zr:Zalaczniki"/>
	</xsl:template>
	<xsl:template match="zr:Zalacznik_PIT-R">
		<xsl:call-template name="Body">
			<xsl:with-param name="naglowek" select="zr:Naglowek"/>
			<xsl:with-param name="deklaracja" select="ancestor::*[local-name()='Deklaracja']"/>
			<xsl:with-param name="Podmiot1" select="ancestor::*[local-name()='Deklaracja']/*[local-name()='Podmiot1']"/>
			<xsl:with-param name="Podmiot2" select="ancestor::*[local-name()='Deklaracja']/*[local-name()='Podmiot2']"/>
			<xsl:with-param name="PozycjeSzczegolowe" select="zr:PozycjeSzczegolowe"/>
		</xsl:call-template>
	</xsl:template>
	<xsl:template name="Body">
		<xsl:param name="naglowek"/>
		<xsl:param name="deklaracja"/>
		<xsl:param name="Podmiot1"/>
		<xsl:param name="Podmiot2"/>
		<xsl:param name="PozycjeSzczegolowe"/>
		<xsl:param name="Zalaczniki"/>
		<xsl:param name="PouczenieApp"/>
		<div class="deklaracja">
			<xsl:call-template name="NaglowekTechniczny">
				<xsl:with-param name="naglowek" select="$naglowek"/>
				<xsl:with-param name="uzycie" select="'deklaracja'"/>
			</xsl:call-template>
			<xsl:call-template name="NaglowekTytulowy">
				<xsl:with-param name="naglowek" select="$naglowek"/>
				<xsl:with-param name="uzycie" select="'deklaracja'"/>
				<xsl:with-param name="nazwa">
          INFORMACJA O WYPŁACONYCH PODATNIKOWI KWOTACH Z TYTUŁU PEŁNIENIA OBOWIĄZKÓW SPOŁECZNYCH I
          OBYWATELSKICH
          <div>
						<span class="opis-tekstowy"> w roku
							<xsl:apply-templates select="ancestor::*[local-name()='Deklaracja']/*[local-name()='Naglowek']/*[local-name()='Rok']"/>
						</span>
					</div>
        </xsl:with-param>
				<xsl:with-param name="podstawy-prawne">
					<xsl:call-template name="PodstawyPrawne"/>
				</xsl:with-param>
			</xsl:call-template>
			<xsl:for-each select="$Podmiot1">
				<xsl:call-template name="SkladajacyPITR">
					<xsl:with-param name="sekcja">B.</xsl:with-param>
				</xsl:call-template>
			</xsl:for-each>
			<xsl:for-each select="$Podmiot2">
				<xsl:call-template name="DanePodatnika">
					<xsl:with-param name="sekcja">C.</xsl:with-param>
				</xsl:call-template>
			</xsl:for-each>
			<xsl:for-each select="$PozycjeSzczegolowe">
				<xsl:call-template name="InformacjaOKwotach">
					<xsl:with-param name="sekcja">D.</xsl:with-param>
				</xsl:call-template>
			</xsl:for-each>
			<xsl:call-template name="Objasnienia"/>
			<xsl:call-template name="PouczeniePITR"/>
		</div>
	</xsl:template>
	<xsl:template name="PodstawyPrawne">
		<table>
			<tr>
				<td class="etykieta" style="width: 15%" valign="top">Składający:</td>
				<td class="wartosc">
          Płatnik podatku dochodowego od osób fizycznych, o którym mowa w art. 41 ust. 1 ustawy z dnia 26 lipca 1991 r. o podatku dochodowym od osób fizycznych (Dz. U. z 2021 r. poz. 1128, z późn. zm.), zwanej dalej „ustawą”.
        </td>
			</tr>
			<tr>
				<td class="etykieta" style="width: 15%" valign="top">Terminy składania:</td>
				<td class="wartosc">
          Do końca stycznia roku następującego po roku podatkowym – dla informacji składanych urzędowi skarbowemu; do końca lutego roku następującego po roku podatkowym – dla informacji przesyłanych podatnikowi; do dnia zaprzestania działalności – w przypadku gdy płatnik zaprzestał działalności przed końcem stycznia lub odpowiednio przed końcem lutego roku następującego po roku podatkowym.
        </td>
			</tr>
			<tr>
				<td class="etykieta" style="width: 15%" valign="top">Otrzymuje:</td>
				<td class="wartosc">
          Podatnik oraz urząd skarbowy<sup>1)</sup> według miejsca zamieszkania podatnika, a w przypadku podatników, o których mowa w art. 3 ust. 2a ustawy, urząd skarbowy w sprawach opodatkowania osób zagranicznych.
        </td>
			</tr>
		</table>
	</xsl:template>
	<xsl:template name="SkladajacyPITR">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/> DANE IDENTYFIKACYJNE PŁATNIKA<br/>
		</h2>
		<xsl:for-each select="ancestor::*[local-name()='Deklaracja']">
		<table class="normalna">
			<xsl:if test="count(*[local-name()='Podmiot1']/*[local-name()='OsobaFizyczna']) &gt; 0">
				<xsl:for-each select="*[local-name()='Podmiot1']/*[local-name()='OsobaFizyczna']">
					<tr>
						<td class="wypelniane">
							<div class="opisrubryki">Identyfikator podatkowy NIP<sup>1)</sup> / numer PESEL składającego</div>
							<xsl:if test="*[local-name()='NIP' ]">
								<xsl:value-of select="*[local-name() = 'NIP']"/>
							</xsl:if>
							<xsl:if test="not(*[local-name()='NIP'])">
								<xsl:apply-templates select="*[local-name() = 'PESEL']"/>
							</xsl:if>
						</td>
					</tr>
					<tr>
						<td class="wypelniane" style="width: 100%">
							<div class="opisrubryki">Rodzaj składającego</div>
							<input type="checkbox" checked="checked" disabled="disabled"/>2. osoba fizyczna
            </td>
					</tr>
					<tr>
						<td class="wypelniane">
							<div class="opisrubryki">
                Nazwisko, pierwsze imię, data urodzenia<font style="font-weight: normal">
									<sup>8)</sup>
								</font>
							</div>
							<xsl:value-of select="*[local-name() = 'Nazwisko']"/> 
              <xsl:value-of select="*[local-name() = 'ImiePierwsze']"/> 
              <xsl:value-of select="*[local-name() = 'DataUrodzenia']"/>
						</td>
					</tr>
				</xsl:for-each>
			</xsl:if>
			<xsl:if test="count(*[local-name()='Podmiot1']/*[local-name()='OsobaNiefizyczna']) &gt; 0">
				<xsl:for-each select="*[local-name()='Podmiot1']/*[local-name()='OsobaNiefizyczna']">
					<tr>
						<td class="wypelniane">
							<div class="opisrubryki">Identyfikator podatkowy NIP / numer PESEL składającego</div>
							<xsl:if test="*[local-name()='NIP' ]">
								<xsl:value-of select="*[local-name() = 'NIP']"/>
							</xsl:if>
							<xsl:if test="not(*[local-name()='NIP'])">
								<xsl:apply-templates select="*[local-name() = 'PESEL']"/>
							</xsl:if>
						</td>
					</tr>
					<tr>
						<td class="wypelniane" style="width: 100%">
							<div class="opisrubryki">Rodzaj składającego</div>
							<input type="checkbox" checked="checked" disabled="disabled"/>1. składający niebędący osobą
              fizyczną
            </td>
					</tr>
					<tr>
						<td class="wypelniane">
							<div class="opisrubryki">Nazwa pełna</div>
							<xsl:apply-templates select="*[local-name() = 'PelnaNazwa']"/>
						</td>
					</tr>
				</xsl:for-each>
			</xsl:if>
		</table>
		</xsl:for-each>
	</xsl:template>
	<xsl:template name="DanePodatnika">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/>&#xA0;DANE IDENTYFIKACYJNE PODATNIKA
    </h2>
		<xsl:for-each select="*[local-name() = 'OsobaFizyczna']">
			<table class="normalna">
				<tr>
					<td class="wypelniane" colspan="3">
						<div class="opisrubryki">
              Identyfikator podatkowy NIP / numer PESEL
            </div>
							<xsl:value-of select="*[local-name()='NIP']"/>
							<xsl:value-of select="*[local-name()='PESEL']"/>
					</td>
				</tr>
				<tr>
					<td class="wypelniane" style="width: 33%">
						<div class="opisrubryki">
              Nazwisko
            </div>
						<div>
							<xsl:value-of select="*[local-name()='Nazwisko']"/>
						</div>
					</td>
					<td class="wypelniane" style="width: 33%">
						<div class="opisrubryki">
              Pierwsze imię
            </div>
						<div>
							<xsl:value-of select="*[local-name()='ImiePierwsze']"/>
						</div>
					</td>
					<td class="wypelniane" style="width: 33%">
						<div class="opisrubryki">
              Data urodzenia
            </div>
						<div>
							<xsl:value-of select="*[local-name()='DataUrodzenia']"/>
						</div>
					</td>
				</tr>
				<!--<tr>
					<td class="wypelniane">
						<div class="opisrubryki">
              Pierwsze imię
            </div>
						<div>
							<xsl:value-of select="*[local-name()='ImiePierwsze']"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="opisrubryki">
              Data urodzenia
            </div>
						<div>
							<xsl:value-of select="*[local-name()='DataUrodzenia']"/>
						</div>
					</td>
				</tr>-->
			</table>
		</xsl:for-each>
	</xsl:template>
	<xsl:template name="InformacjaOKwotach">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/> INFORMACJA O KWOTACH WYPŁACONYCH PODATNIKOWI
    </h2>
		<table class="normalna">
			<tr>
				<th class="niewypelniane" style="width: 10%">Miesiąc, za który dokonano wypłaty</th>
				<th class="niewypelniane" style="width: 23%">Kwota wypłacona</th>
				<th class="niewypelniane" style="width: 23%">
          Kwota wolna od podatku dochodowego na podstawie art. 21
          ust. 1 pkt 16 lit. b ustawy
        </th>
				<th class="niewypelniane" style="width: 23%">
          Kwota wolna od podatku dochodowego na podstawie art. 21
          ust. 1 pkt 17 ustawy
        </th>
				<th class="niewypelniane" style="width: 21%">
          Kwota po odliczeniu kwot wolnych od podatku<br/>b - (c + d)
        </th>
			</tr>
			<tr>
				<th class="niewypelniane" style="width: 10%">a</th>
				<th class="niewypelniane" style="width: 23%">b</th>
				<th class="niewypelniane" style="width: 23%">c</th>
				<th class="niewypelniane" style="width: 23%">d</th>
				<th class="niewypelniane" style="width: 21%">e</th>
			</tr>
		</table>
		<table class="normalna">
			<tr>
				<td class="miesiac" style="width: 10%">Styczeń</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">12.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_12']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">13.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_13']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">14.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_14']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">15.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_15']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Luty</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">16.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_16']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">17.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_17']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">18.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_18']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">19.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_19']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Marzec</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">20.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_20']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">21.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_21']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">22.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_22']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">23.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_23']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Kwiecień</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">24.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_24']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">25.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_25']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">26.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_26']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">27.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_27']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Maj</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">28.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_28']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">29.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_29']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">30.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_30']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">31.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_31']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Czerwiec</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">32.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_32']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">33.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_33']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">34.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_34']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">35.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_35']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Lipiec</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">36.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_36']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">37.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_37']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">38.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_38']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">39.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_39']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Sierpień</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">40.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_40']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">41.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_41']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">42.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_42']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">43.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_43']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Wrzesień</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">44.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_44']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">45.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_45']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">46.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_46']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">47.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_47']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Październik</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">48.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_48']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">49.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_49']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">50.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_50']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">51.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_51']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Listopad</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">52.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_52']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">53.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_53']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">54.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_54']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">55.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_55']"/>
					</div>
				</td>
			</tr>
			<tr>
				<td class="miesiac" style="width: 10%">Grudzień</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">56.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_56']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">57.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_57']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 23%">
					<div class="opisrubryki">58.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_58']"/>
					</div>
				</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">59.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_59']"/>
					</div>
				</td>
			</tr>
		</table>
		<table class="normalna">
			<tr>
				<td class="niewypelnianeopisy" style="width: 79%">Razem</td>
				<td class="wypelniane" style="width: 21%">
					<div class="opisrubryki">60.</div>
					<div class="kwota">
						<xsl:value-of select="*[local-name()='P_60']"/>
					</div>
				</td>
			</tr>
		</table>
	</xsl:template>
	<xsl:template name="Objasnienia">
		<h3 align="justify">
			<font size="2pt">
				<div class="objaśnienia" style="width:100%" align="justify">
					<sup>1)</sup>
          Ilekroć w informacji jest mowa o urzędzie skarbowym, w tym urzędzie skarbowym, do którego adresowana jest informacja – oznacza to urząd skarbowy, przy pomocy którego właściwy dla podatnika naczelnik urzędu skarbowego wykonuje swoje zadania.
          <br/>
					<sup>2)</sup>
          Zgodnie z art. 81 ustawy z dnia 29 sierpnia 1997 r. – Ordynacja podatkowa (Dz. U. z 2021 r. poz. 1540, z późn. zm.).
          <br/>
				</div>
			</font>
		</h3>
		<br/>
		<h2 class="tekst">Objaśnienia</h2>
		<h3 align="justify">
			<font size="2pt">
				<div class="objaśnienia" style="width:100%" align="justify">
          1. W części D:
          <div style="margin-left: 20px;" align="justify">
            1) w kolumnie b – płatnik wykazuje ogólną kwotę wypłat należności dokonanych w danym miesiącu, z uwzględnieniem kwot wolnych od podatku dochodowego na podstawie art. 21 ust. 1 pkt 16 lit. b i pkt 17 ustawy,
            <br/>
            2) w kolumnie c – płatnik wykazuje kwoty diet i innych należności, wypłaconych osobom pełniącym obowiązki społeczne i obywatelskie, wolnych od podatku dochodowego na podstawie art. 21 ust. 1 pkt 16 lit. b ustawy,
            <br/>
            3) w kolumnie d – płatnik wykazuje kwoty diet oraz kwoty stanowiące zwrot kosztów, wypłaconych osobom pełniącym obowiązki społeczne i obywatelskie, wolnych od podatku dochodowego na podstawie art. 21 ust. 1 pkt 17 ustawy,
            <br/>
            4) w kolumnie e – płatnik wykazuje nadwyżkę między kwotą wypłaconych należności a sumą kwot wolnych od podatku dochodowego, która podlega opodatkowaniu podatkiem dochodowym.
          </div>
          2. Sumę kwot wykazanych w kolumnie e płatnik wykazuje w wierszu 5 części E informacji PIT-11.
          <br/>
          3. W sytuacji gdy płatnik wypłaca osobie fizycznej jedynie należności z tytułu pełnienia obowiązków społecznych i obywatelskich i należności te nie przekraczają kwot wolnych od podatku dochodowego, płatnik nie ma obowiązku sporządzania informacji PIT-11, a jedynie informację PIT-R. Jeden egzemplarz informacji płatnik przesyła do urzędu skarbowego według miejsca zamieszkania podatnika, drugi egzemplarz przekazuje podatnikowi.
          <br/>
					<br/>
				</div>
			</font>
		</h3>
	</xsl:template>
	<xsl:template name="PouczeniePITR">
		<h2 class="tekst">Pouczenie</h2>
    Za uchybienie obowiązkom płatnika grozi odpowiedzialność przewidziana w Kodeksie karnym skarbowym.
  </xsl:template>
</xsl:stylesheet>

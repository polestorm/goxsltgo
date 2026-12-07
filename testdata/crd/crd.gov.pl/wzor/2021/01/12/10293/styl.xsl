<?xml version="1.0" encoding="UTF-8"?><xsl:stylesheet xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:pf="http://crd.gov.pl/wzor/2021/01/12/10293/" version="1.0">
	<xsl:import href="http://crd.gov.pl/xml/schematy/dziedzinowe/mf/2020/03/12/eD/DefinicjeSzablony/Posredni_wspolne_v8-0E.xsl"/>
	<xsl:output method="html" encoding="UTF-8" indent="yes" version="4.01" doctype-public="-//W3C//DTD HTML 4.01//EN" doctype-system="http://www.w3.org/TR/html4/strict.dtd"/>
	<xsl:template name="TytulDokumentu">INFORMACJA PODSUMOWUJĄCA O DOKONANYCH WEWNĄTRZWSPÓLNOTOWYCH TRANSAKCJACH</xsl:template>
	<xsl:template name="StyleDlaFormularza">
		<style type="text/css">
		 .tlo-formularza { background-color:#4169E1; }
		</style>
	</xsl:template>
	<xsl:template match="pf:Deklaracja">
		<div class="deklaracja">
			<xsl:call-template name="NaglowekTechniczny">
				<xsl:with-param name="uzycie" select="'deklaracja'"/>
				<xsl:with-param name="naglowek" select="pf:Naglowek"/>
			</xsl:call-template>
			<xsl:call-template name="NaglowekTytulowy">
				<xsl:with-param name="naglowek" select="pf:Naglowek"/>
				<xsl:with-param name="uzycie" select="'deklaracja'"/>
				<xsl:with-param name="nazwa">				
					<img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAC0AAAAeCAIAAAA3lgDOAAAACXBIWXMAAAsTAAALEwEAmpwYAAACEElEQVR4nN1XPUsjURS9N3mTERJB1BgSI2QVpzKuIIgQsbWSXVjdagtxG/+A7cKC2IhsbaW1uCzb2ohFIqKFlfiFkdVEHY0ISdDJzPgsRkKMrnOfk+DHKYZhzrlvDvfdd4ZB6J6BVwDXSxu4wzvyEW1Ov4wPX41m3SDCaCwxNzI7GksglrNV9IEIneHU1JffneEUInAOe6rfw8w91c95OVtFH5xDRyg91r/cEUpzDgCweRyM/vyxeRx8lKUDRc9tV8thwZA8TN84bBFlK+BDCai7qp9zgXYj8vams53TJorYDaFBW1HPh4NfX+c/ho/W/0WuCh7Kug2+/MSnv9/74lsnwdRlna2eNB9ryYjMDJO7MjkvRQ8AmZzX5C6ZGWvJCEVP2hdZMjxuU3IbF3mqDwCo9+Z1kxVMt6YzW7G9AgA0nWk6A5DpJgBAyDRpX5wkJrHWZk6txJz8/Me4YRtHgkdRpNamH2WJKQShWvs5bfTlznM+6ypmRKRWOE+rBOr3RQmoiGIbg8iVgEoUk/N0+Fl5GotvnVY2T6Vn5an01vKU1A9NZ9lruWjiW+/qE+Iie5H3Zq9ligkgzkcRiDA+sDg9tKDfsJX9NuthtDmtZmv/xxIh5gMAZGYeZBpXk63J84ayxOT8Hiu0LKlppVjaVpa2Fev+YWKWskJwmmNO0rYUTv9frNc7NFEBH5XCa/FxC+OfIgRvUuV3AAAAAElFTkSuQmCC"/>
					INFORMACJA PODSUMOWUJĄCA O DOKONANYCH WEWNĄTRZWSPÓLNOTOWYCH TRANSAKCJACH I PRZEMIESZCZENIACH TOWARÓW W PROCEDURZE MAGAZYNU TYPU CALL-OFF STOCK</xsl:with-param>
				<xsl:with-param name="objasnienie"><br/></xsl:with-param>
				<xsl:with-param name="podstawy-prawne">
					<table>
						<tr>
							<td class="etykieta" valign="top">Podstawa prawna:</td>
							<td class="wartosc">Art.100 ustawy z dnia 11 marca 2004 r. o podatku od towarów i usług (Dz. U. z 2020 r. poz. 106, z późn. zm.), zwanej dalej „ustawą”.</td>
						</tr>
						<tr>
							<td class="etykieta" valign="top">Składający:</td>
							<td class="wartosc">Podatnicy podatku od towarów i usług oraz osoby prawne niebędące podatnikami w rozumieniu art.15 ustawy - zarejestrowani jako podatnicy VAT UE, dokonujący wewnątrzwspólnotowej dostawy towarów, wewnątrzwspólnotowego nabycia towarów, wewnątrzwspólnotowego świadczenia usług lub dokonujący przemieszczenia towarów w procedurze magazynu typu call-off stock na terytorium państwa członkowskiego inne niż terytorium kraju.</td>
						</tr>
					</table>
				</xsl:with-param>
			</xsl:call-template>
			<xsl:call-template name="MiejsceICelVATUE">
				<xsl:with-param name="sekcja">A. </xsl:with-param>
			</xsl:call-template>
			<xsl:for-each select="pf:Podmiot1">
				<xsl:call-template name="Podmiot">
					<xsl:with-param name="sekcja">B. </xsl:with-param>
				</xsl:call-template>
			</xsl:for-each>
			<xsl:call-template name="Dane1">
				<xsl:with-param name="sekcja">C. </xsl:with-param>
			</xsl:call-template>
			<xsl:call-template name="Dane2">
				<xsl:with-param name="sekcja">D. </xsl:with-param>
			</xsl:call-template>
			<xsl:call-template name="Dane3">
				<xsl:with-param name="sekcja">E. </xsl:with-param>
			</xsl:call-template>
				<xsl:call-template name="Dane4">
				<xsl:with-param name="sekcja">F. </xsl:with-param>
			</xsl:call-template>
			<xsl:call-template name="ObjasnieniaVATUE"/>
			<xsl:call-template name="PouczenieVATUE"/>
		</div>
	</xsl:template>
	<xsl:template name="MiejsceICelVATUE">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/> MIEJSCE SKŁADANIA INFORMACJI</h2>
		<table class="normalna">
			<tr>
				<td class="niewypelnianeopisy" style="width:33%">Urząd skarbowy, do którego jest adresowana informacja<sup>1)</sup></td>
				<td class="wypelniane" style="width:auto">
					<xsl:apply-templates select="*[local-name()='Naglowek']/*[local-name()='KodUrzedu']"/>
				</td>
			</tr>
		</table>
	</xsl:template>
	<xsl:template name="Dane1">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/>INFORMACJA O WEWNĄTRZWSPÓLNOTOWYCH DOSTAWACH TOWARÓW</h2>
		<table class="normalna">
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">Kod kraju </td>
				<td class="niewypelniane" style="width: 46%">Numer identyfikacyjny VAT kontrahenta</td>
				<td class="niewypelniane" style="width: 30%">Łączna wartość transakcji w zł</td>
				<td class="niewypelniane" style="width: 10%">Transakcje trójstronne</td>
			</tr>
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">a </td>
				<td class="niewypelniane" style="width: 46%">b</td>
				<td class="niewypelniane" style="width: 30%">c</td>
				<td class="niewypelniane" style="width: 10%">d</td>
			</tr>
			<xsl:for-each select=".//pf:Grupa1">
				<tr>
					<td class="niewypelniane">
						<div class="tekst">
							<xsl:value-of select="position()"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Da"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Db"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Dc"/>
						</div>
					</td>
					<td class="wypelniane">
						<xsl:choose>
							<xsl:when test="pf:P_Dd =2">
								<input type="checkbox" checked="checked" disabled="disabled"/> tak
							</xsl:when>
							<xsl:when test="pf:P_Dd =1">
								<input type="checkbox" checked="checked" disabled="disabled"/> nie
							</xsl:when>
						</xsl:choose>
					</td>
				</tr>
			</xsl:for-each>
		</table>
	</xsl:template>
	<xsl:template name="Dane2">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/>INFORMACJA O WEWNĄTRZWSPÓLNOTOWYCH NABYCIACH TOWARÓW</h2>
		<table class="normalna">
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">Kod kraju </td>
				<td class="niewypelniane" style="width: 46%">Numer identyfikacyjny VAT kontrahenta</td>
				<td class="niewypelniane" style="width: 30%">Łączna wartość transakcji w zł</td>
				<td class="niewypelniane" style="width: 10%">Transakcje trójstronne</td>
			</tr>
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">a </td>
				<td class="niewypelniane" style="width: 46%">b</td>
				<td class="niewypelniane" style="width: 30%">c</td>
				<td class="niewypelniane" style="width: 10%">d</td>
			</tr>
			<xsl:for-each select=".//pf:Grupa2">
				<tr>
					<td class="niewypelniane">
						<div class="tekst">
							<xsl:value-of select="position()"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Na"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Nb"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Nc"/>
						</div>
					</td>
					<td class="wypelniane">
						<xsl:choose>
							<xsl:when test="pf:P_Nd =2">
								<input type="checkbox" checked="checked" disabled="disabled"/> tak
							</xsl:when>
							<xsl:when test="pf:P_Nd =1">
								<input type="checkbox" checked="checked" disabled="disabled"/> nie
							</xsl:when>
						</xsl:choose>
					</td>
				</tr>
			</xsl:for-each>
		</table>
	</xsl:template>
	<xsl:template name="Dane3">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/>INFORMACJA O WEWNĄTRZWSPÓLNOTOWYM ŚWIADCZENIU USŁUG</h2>
		<table class="normalna">
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">Kod kraju </td>
				<td class="niewypelniane" style="width: 46%">Numer identyfikacyjny VAT kontrahenta</td>
				<td class="niewypelniane" style="width: 40%">Łączna wartość transakcji w zł</td>
			</tr>
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">a </td>
				<td class="niewypelniane" style="width: 46%">b</td>
				<td class="niewypelniane" style="width: 30%">c</td>
			</tr>
			<xsl:for-each select=".//pf:Grupa3">
				<tr>
					<td class="niewypelniane">
						<div class="tekst">
							<xsl:value-of select="position()"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Ua"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Ub"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Uc"/>
						</div>
					</td>
				</tr>
			</xsl:for-each>
		</table>
	</xsl:template>	
	<xsl:template name="Dane4">
		<xsl:param name="sekcja"/>
		<h2 class="tytul-sekcja-blok">
			<xsl:value-of select="$sekcja"/>INFORMACJA O PRZEMIESZCZENIACH TOWARÓW W PROCEDURZE MAGAZYNU TYPU CALL-OFF STOCK NA TERYTORIUM PAŃSTWA CZŁONKOWSKIEGO INNE NIŻ TERYTORIUM KRAJU</h2>
		<table class="normalna">
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">Kod kraju </td>
				<td class="niewypelniane" style="width: 46%">Numer identyfikacyjny VAT kontrahenta</td>
				<td class="niewypelniane" style="width: 30%">Numer identyfikacyjny VAT kontrahenta zastąpionego</td>
				<td class="niewypelniane" style="width: 10%">Powrotne przemieszczenie</td>
			</tr>
			<tr>
				<td class="niewypelniane" style="width: 4%"/>
				<td class="niewypelniane" style="width: 10%">a </td>
				<td class="niewypelniane" style="width: 46%">b</td>
				<td class="niewypelniane" style="width: 30%">c</td>
				<td class="niewypelniane" style="width: 10%">d</td>
			</tr>
			<xsl:for-each select=".//pf:Grupa4">
				<tr>
					<td class="niewypelniane">
						<div class="tekst">
							<xsl:value-of select="position()"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Ca"/>
						</div>
					</td>
					<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Cb"/>
						</div>
					</td>
						<td class="wypelniane">
						<div class="kwota">
							<xsl:value-of select="pf:P_Cc"/>
						</div>
					</td>
					<td class="wypelniane">
						<xsl:choose>
							<xsl:when test="pf:P_Cd =1">
								<input type="checkbox" checked="checked" disabled="disabled"/><span class="opis-tekstowy"> 1. pozycja nie dotyczy powrotnego przemieszczenia</span>
							</xsl:when>
							<xsl:when test="pf:P_Cd =2">
								<input type="checkbox" checked="checked" disabled="disabled"/><span class="opis-tekstowy"> 2. pozycja dotyczy powrotnego przemieszczenia</span>
							</xsl:when>
						</xsl:choose>
					</td>
				</tr>
			</xsl:for-each>
		</table>
	</xsl:template>
	<xsl:template name="ObjasnieniaVATUE">
		<h2 class="tekst">Objaśnienia</h2>
		<h3 align="justify">
			<font size="2pt">
				<sup>1)</sup> Przez urząd skarbowy, do którego jest adresowana informacja, rozumie się urząd skarbowy, przy pomocy którego właściwy dla podatnika naczelnik urzędu skarbowego wykonuje swoje zadania.<br/>
        </font>
		</h3>
	</xsl:template>
	<xsl:template name="PouczenieVATUE">
		<xsl:if test="pf:Pouczenie =1">
			<h2 class="tekst">Pouczenie</h2>
			<h3 align="justify">Za podanie nieprawdy lub zatajenie prawdy grozi odpowiedzialność przewidziana w Kodeksie karnym skarbowym.</h3>
		</xsl:if>
		<div class="lamstrone"/>
	</xsl:template>
</xsl:stylesheet>